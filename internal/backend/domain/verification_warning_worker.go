package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/acquisition"
)

func reviewedArticles(s verificationSourceState) bool {
	policy := s.Configuration.LocalProcessing
	return s.Product == "municipal" && s.isPrimaryChannel() && policy != nil && len(policy.HTMLBodySelectors) > 0
}

type warningRow struct {
	version  int64
	issuance string
	fact     acquisition.RegionalFact
	fields   map[string]EvidenceSelection
}

func (w *VerificationWorker) compareNotices(ctx context.Context, at time.Time, source verificationSourceState, municipal []verificationDocument, sources []verificationSourceState, platform verificationSourceState, matches map[int64][]int64) (int, error) {
	var ids []int64
	for _, d := range municipal {
		if d.Source.ID == source.ID && d.Version.Complete && d.Extraction > 0 {
			ids = append(ids, d.Version.ID)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	// Only current, non-archived interpretations of articles can originate
	// automatic comparisons. A retained primary can still support other checks.
	rows, err := w.Store.pool.Query(ctx, `SELECT v.id FROM retained_versions v
 WHERE v.id=ANY($1) AND NOT EXISTS(SELECT 1 FROM interpretation_archives a WHERE a.document_version_id=v.id AND a.archived_at<=$2)
 AND (SELECT c.relevant AND c.content_complete FROM classification_results c JOIN processing_runs p ON p.id=c.run_id
 WHERE c.document_version_id=v.id AND c.created_at<=$2 AND p.workload<>'evaluation' ORDER BY c.created_at DESC,c.run_id DESC LIMIT 1)`, ids, at)
	if err != nil {
		return 0, err
	}
	eligible := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		eligible[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(eligible) == 0 {
		return 0, nil
	}
	mapping, err := w.Store.LookupMunicipality(ctx, Lookup{ISTAT: source.Territory})
	if err != nil {
		return 0, err
	}
	var place MunicipalityCandidate
	if len(mapping.Candidates) == 1 {
		place = mapping.Candidates[0]
	}
	base := w.check("regional", verificationDocument{}, nil, sources, at, true)

	cache := map[string][]warningRow{}
	count := 0
	for _, d := range municipal {
		if !eligible[d.Version.ID] {
			continue
		}
		var meta struct {
			Published string `json:"source_publication_date"`
		}
		_ = json.Unmarshal(d.Version.Metadata, &meta)
		for _, literal := range d.Texts {
			if literal.Selection.ResourceURL != d.URL || literal.Selection.JSONPointer != "" || literal.Selection.Page != 0 {
				continue
			}
			for ordinal, claim := range warningClaims(literal, meta.Published) {
				regional := base
				info := claim.search
				if len(place.Zones) == 1 && place.Zones[0].TerritorialScope == "whole_municipality" && place.MappingVersionID != nil {
					info.Zone = place.Zones[0].Zone
					info.Mapping = *place.MappingVersionID
					info.Applicability = place.MappingApplicability
				}
				day, _ := time.Parse(time.DateOnly, info.Date)
				switch {
				case base.State != "missing":
				case !d.Source.Healthy:
					regional.State, regional.Reason = "unavailable", "municipal_check_incomplete_or_delayed"
				case info.Date == "":
					regional.State, regional.Reason = "unavailable", "notice_date_or_clock_unresolved"
				case info.Zone == "" || place.MappingApplicableFrom != nil && day.Before(*place.MappingApplicableFrom) || place.MappingApplicableTo != nil && day.After(*place.MappingApplicableTo):
					regional.State, regional.Reason = "unavailable", "zone_mapping_unresolved"
				default:
					options, ok := cache[info.Date]
					if !ok {
						options, err = w.warningRows(ctx, base.SourceID, info.Zone, info.Date, at)
						if err != nil {
							return count, err
						}
						cache[info.Date] = options
					}
					regional = compareWarning(claim, regional, options)
				}
				info.Result = regional.Reason
				other := VerificationCheck{Role: "platform", State: "missing", Reason: "no_retained_counterpart", CheckedAt: at, VerificationEvidence: VerificationEvidence{SourceID: platform.ID}}
				switch links := matches[d.Version.ID]; {
				case platform.ID == "":
					other.State, other.Reason = "unavailable", "no_unique_platform_source"
				case !platform.Enabled || !platform.Healthy:
					other.State, other.Reason = "unavailable", "platform_check_incomplete_or_delayed"
				case len(links) > 1:
					other.State, other.Reason = "unavailable", "counterpart_ambiguous"
				case len(links) == 1:
					other.State, other.Reason, other.VersionID = "available", "article_match_only", links[0]
				}
				request := VerificationRequest{notice: &info, ComparisonOnly: true, Kind: "regional_record", MunicipalityISTAT: d.Source.Territory,
					CandidateKey: fmt.Sprintf("municipal-warning-%s-%d", verificationHash(d.URL), ordinal+1),
					Candidate:    VerificationEvidence{SourceID: d.Source.ID, VersionID: d.Version.ID, Fields: claim.fields}, Checks: []VerificationCheck{regional, other}}
				n, err := w.recordAutomatic(ctx, request, at)
				if err != nil {
					return count, err
				}
				count += n
			}
		}
	}
	return count, nil
}

// Use projected validity to find historical editions, never the latest version
// of the mutable bulletin URL. Re-read explicit HTML rows before comparing.
func (w *VerificationWorker) warningRows(ctx context.Context, source, zone, date string, at time.Time) ([]warningRow, error) {
	rows, err := w.Store.pool.Query(ctx, `SELECT DISTINCT v.id,d.official_url
 FROM domain_regional_facts f JOIN domain_regional_records r ON r.id=f.regional_record_id
 JOIN domain_temporal_values t ON t.entity_kind='regional_record' AND t.entity_id=r.id AND t.meaning='validity'
 JOIN retained_versions v ON v.id=r.document_version_id JOIN retained_documents d ON d.id=v.document_id
 WHERE f.zone=$1 AND r.source_id=$2 AND d.source_id=r.source_id AND r.product='criticality' AND NOT r.municipal_republication
 AND v.complete AND r.recorded_at<=$3 AND t.created_at<=$3 AND v.first_acquired_at<=$3
 AND (t.end_instant AT TIME ZONE 'Europe/Rome')::date=$4::date
 ORDER BY v.id LIMIT 101`, zone, source, at, date)
	if err != nil {
		return nil, err
	}
	type document struct {
		id  int64
		url string
	}
	var docs []document
	for rows.Next() {
		var d document
		if err := rows.Scan(&d.id, &d.url); err != nil {
			rows.Close()
			return nil, err
		}
		docs = append(docs, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(docs) > 100 {
		return nil, fmt.Errorf("warning edition limit reached")
	}
	var options []warningRow
	for _, d := range docs {
		raw, err := w.Documents.Read(ctx, d.id, d.url)
		if err != nil {
			return nil, err
		}
		options = append(options, criticalityRows(raw, d.id, d.url, zone, date)...)
	}
	return options, nil
}

func criticalityRows(raw []byte, version int64, url, zone, date string) []warningRow {
	projection, err := acquisition.ProjectRegionalHTML(ProductCriticality, raw)
	if err != nil {
		return nil
	}
	text, err := verificationHTMLText(string(raw))
	if err != nil {
		return nil
	}
	literal := verificationLiteral{Text: text, Selection: EvidenceSelection{ResourceURL: url, Locator: "CFR original HTML"}}
	edition := regionalEditionSelectors(verificationDocument{Source: verificationSourceState{Product: ProductCriticality}, Texts: []verificationLiteral{literal}})
	issued, ok := edition["issuance"]
	if !ok {
		return nil
	}
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		return nil
	}
	var result []warningRow
	for _, f := range projection.Facts {
		if f.Zone != zone || f.Start == nil || f.End == nil || f.End.In(rome).Format(time.DateOnly) != date {
			continue
		}
		locator, rawRow, ok := strings.Cut(f.Locator, ": ")
		cells := strings.Split(rawRow, " | ")
		if !ok || len(cells) != 4 {
			continue
		}
		row := strings.Join(cells, " ")
		offset := strings.Index(text, row)
		if offset < 0 || strings.Count(text, row) != 1 {
			continue
		}
		fields := map[string]EvidenceSelection{"issuance": issued}
		if product, ok := edition["product"]; ok {
			fields["product"] = product
		}
		for i, name := range []string{"zone", "risk", "validity", "level"} {
			s := literal.Selection
			s.Locator = locator
			s.StartByte, s.EndByte = offset, offset+len(cells[i])
			if name == "zone" {
				for _, m := range zoneToken.FindAllStringIndex(cells[i], -1) {
					if cells[i][m[0]:m[1]] == zone {
						s.StartByte, s.EndByte = offset+m[0], offset+m[1]
						break
					}
				}
			}
			fields[name] = s
			offset += len(cells[i]) + 1
		}
		z := fields["zone"]
		if text[z.StartByte:z.EndByte] != zone || warningValue("risk", f.Label) != f.Risk || warningValue("level", cells[3]) != f.Level {
			continue
		}
		result = append(result, warningRow{version, text[issued.StartByte:issued.EndByte], f, fields})
	}
	return result
}

// Compare the clocks before considering risk. A different risk at the same
// hours is informative. Color never breaks a tie between candidate editions.
func compareWarning(c warningClaim, check VerificationCheck, options []warningRow) VerificationCheck {
	var exact, other, sameRisk []warningRow
	for _, row := range options {
		f := row.fact
		sameTime := f.End.Equal(c.end) && (c.start.IsZero() || f.Assumption == "" && f.Start.Equal(c.start))
		switch {
		case sameTime && f.Risk == c.risk:
			exact = append(exact, row)
		case sameTime:
			other = append(other, row)
		case f.Risk == c.risk && f.Assumption == "":
			sameRisk = append(sameRisk, row)
		}
	}
	choices := exact
	reason := "notice_fields_agree"
	if len(choices) == 0 {
		choices, reason = other, "notice_risk_differs"
	}
	if len(choices) == 0 {
		choices, reason = sameRisk, "notice_hours_differ"
	}
	if len(choices) == 0 {
		check.Reason = "no_matching_cfr_interval"
		return check
	}
	selected := choices[0]
	// Identical republications of the same table row in one issuance are a single observation.
	if slices.ContainsFunc(choices[1:], func(r warningRow) bool {
		return r.issuance != selected.issuance || r.fact.Level != selected.fact.Level || r.fact.Risk != selected.fact.Risk || r.fact.Original != selected.fact.Original
	}) {
		check.State, check.Reason = "unavailable", "cfr_edition_or_row_ambiguous"
		return check
	}
	if len(exact) > 0 {
		if selected.fact.Level != c.level {
			reason = "notice_level_differs"
		} else if c.start.IsZero() {
			reason = "notice_end_only_agrees"
		}
	}
	check.VersionID, check.Fields = selected.version, selected.fields
	check.State, check.Reason = "available", reason
	return check
}
