package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/classification"
	"github.com/Balestrino/italian-weather-alert/internal/backend/extraction"
)

// Only comparison-only local receipts use these normalizations. The passage
// stays byte-for-byte attributable to the selected source.
const actPattern = `(?i)\b(ordinanza|ordinance)\s+(?:(?:numero|n\.?[°º]?)\s*)?([0-9]+(?:/[0-9]{4})?)`

var (
	actReference = regexp.MustCompile("^" + actPattern + "$")
	actMention   = regexp.MustCompile(`(?i)\b(?:ordinanz[ae]|ordinances?)\b`)
	actEdition   = regexp.MustCompile(actPattern + `\s+del\s+([0-9]{1,2}/[0-9]{1,2}/[0-9]{4})\b`)
	revokedAct   = regexp.MustCompile(`(?i)\b(?:revoc\w*|annull\w*|sostituisc\w*)\b`)
	apostrophes  = strings.NewReplacer("’", "'", "‘", "'", "ʼ", "'")
)

func measureValue(name, raw string) string {
	value := normalizedField(name, raw)
	switch name {
	case "kind":
		switch value {
		case "chiuso", "chiusa", "chiusi", "chiuse":
			return "closure"
		}
	case "subject", "place":
		return apostrophes.Replace(value)
	case "reference":
		if parts := actReference.FindStringSubmatch(value); parts != nil {
			return parts[1] + " " + parts[2]
		}
	case "edition":
		if date, err := time.Parse("2/1/2006", raw); err == nil {
			return date.Format(time.DateOnly)
		}
	}
	return value
}

// A short subject and a more specific place may describe a single named
// structure. Use the full wording only if both extracts cite the same PDF
// passage and the short side also attributes the place to that passage.
func sharedSubject(short, long extraction.Measure) bool {
	if short.Place == nil || long.Place != nil {
		return false
	}
	full := measureValue("subject", long.Subject)
	if full != measureValue("place", *short.Place) || !strings.HasPrefix(full, measureValue("subject", short.Subject)+" ") {
		return false
	}
	for _, e := range short.Evidence {
		if e.Field != "subject" || e.Page == nil || !strings.Contains(measureValue("subject", e.Quote), full) {
			continue
		}
		cites := func(m extraction.Measure, field string) bool {
			return slices.ContainsFunc(m.Evidence, func(other extraction.Evidence) bool {
				return other.Field == field && other.ResourceURL == e.ResourceURL && other.Page != nil && *other.Page == *e.Page && cleanLiteral(other.Quote) == cleanLiteral(e.Quote)
			})
		}
		if cites(short, "place") && cites(long, "subject") {
			return true
		}
	}
	return false
}

// Never pick an action to break a tie between measures.
func municipalMeasure(candidate extraction.Measure, measures []extraction.Measure) (extraction.Measure, *extraction.Measure, string) {
	var matched *extraction.Measure
	selected := candidate
	subject := measureValue("subject", candidate.Subject)
	for _, m := range measures {
		if subject == "" || m.Subject == "" {
			continue
		}
		switch {
		case subject != measureValue("subject", m.Subject):
			if sharedSubject(candidate, m) {
				selected.Subject = *candidate.Place
			} else if sharedSubject(m, candidate) {
				m.Subject = *m.Place
			} else {
				continue
			}
		case candidate.Place != nil && m.Place != nil:
			if measureValue("place", *candidate.Place) != measureValue("place", *m.Place) {
				continue
			}
		case candidate.Place != nil || m.Place != nil:
			place := candidate.Place
			if place == nil {
				place = m.Place
			}
			name := measureValue("place", *place)
			start := strings.Index(subject, name)
			if name == "" || start < 0 || !verificationWordBounds(subject, start, start+len(name)) {
				continue
			}
		}
		if matched != nil {
			return candidate, nil, "municipal_measure_ambiguous"
		}
		matched = &m
	}
	if matched == nil {
		return candidate, nil, "municipal_measure_not_matched"
	}
	return selected, matched, "municipal_measure_matched"
}

func measureComparisonReason(reason string, candidate, primary ChannelEvidence) string {
	switch reason {
	case "platform_no_validated_extraction", "platform_no_extracted_measure", "municipal_no_validated_extraction", "municipal_measure_ambiguous", "municipal_measure_not_matched":
		if len(primary.Fields) == 0 {
			return reason
		}
	}
	for _, name := range localIdentity {
		a, b := candidate.Fields[name].Value, primary.Fields[name].Value
		if a == "" || b == "" {
			return "act_" + name + "_missing"
		}
		if a != b {
			return "act_" + name + "_different"
		}
	}
	return "identity_or_edition_or_validity_not_established"
}

func measureSelectors(document verificationDocument, m extraction.Measure) map[string]EvidenceSelection {
	fields := map[string]EvidenceSelection{}
	values := map[string]string{"subject": m.Subject}
	if m.Place != nil {
		values["place"] = *m.Place
	}
	var owner *verificationLiteral
	ambiguousOwner := false
	for i := range document.Texts {
		literal := &document.Texts[i]
		var ocr classification.NormalizedText
		for _, evidence := range m.Evidence {
			if literal.Selection.ResourceURL != evidence.ResourceURL || (evidence.Page == nil) != (literal.Selection.Page == 0) || evidence.Page != nil && literal.Selection.Page != *evidence.Page {
				continue
			}
			if evidence.Field != "kind" && values[evidence.Field] == "" {
				continue
			}
			text, quote, needle := literal.Text, cleanLiteral(evidence.Quote), cleanLiteral(values[evidence.Field])
			if evidence.Page != nil {
				if ocr.Text == "" {
					ocr = classification.NormalizeOCR(text)
				}
				text = ocr.Text
				quote = classification.NormalizeOCR(quote).Text
				needle = classification.NormalizeOCR(needle).Text
			}
			start := strings.Index(text, quote)
			if quote == "" || start < 0 {
				continue
			}
			if evidence.Field == "kind" {
				for _, word := range strings.Fields(quote) {
					word = strings.Trim(word, ".,;:!?()\"«»")
					if measureValue("kind", word) == m.Kind {
						needle = word
						break
					}
				}
			}
			offset := strings.Index(quote, needle)
			if needle == "" || offset < 0 {
				continue
			}
			s := literal.Selection
			s.StartByte = start + offset
			s.EndByte = s.StartByte + len(needle)
			if evidence.Page != nil {
				var ok bool
				s.StartByte, s.EndByte, ok = ocr.SourceRange(s.StartByte, s.EndByte)
				if !ok {
					continue
				}
			}
			if s.EndByte-s.StartByte > 2000 || !verificationWordBounds(literal.Text, s.StartByte, s.EndByte) ||
				measureValue(evidence.Field, literal.Text[s.StartByte:s.EndByte]) != measureValue(evidence.Field, needle) {
				continue
			}
			// A CMS can repeat the same quotation in the title, summary and
			// body. Keep the first literal witness for the extracted value,
			// but never borrow an act or period from an ambiguous context.
			if evidence.Field == "subject" {
				if owner != nil && owner != literal || strings.Count(text, quote) > 1 {
					ambiguousOwner = true
				}
				owner = literal
			}
			if _, found := fields[evidence.Field]; !found {
				fields[evidence.Field] = s
			}
		}
	}
	if owner != nil && !ambiguousOwner {
		selectAct(fields, *owner)
		selectValidity(fields, *owner, m)
	}
	return fields
}

// Only the subject's own literal may establish the act. Even an undated
// second reference, or a revocation, makes attribution unsafe.
func selectAct(fields map[string]EvidenceSelection, owner verificationLiteral) {
	if len(actMention.FindAllStringIndex(owner.Text, 2)) != 1 || revokedAct.MatchString(owner.Text) {
		return
	}
	match := actEdition.FindStringSubmatchIndex(owner.Text)
	if match == nil {
		return
	}
	date, err := time.Parse("2/1/2006", owner.Text[match[6]:match[7]])
	if err != nil || date.Year() == 0 {
		return
	}
	s := owner.Selection
	s.StartByte, s.EndByte = match[0], match[5]
	if s.EndByte-s.StartByte > 2000 {
		return
	}
	fields["reference"] = s
	s.StartByte, s.EndByte = match[6], match[7]
	fields["edition"] = s
}

// Keep date-only intervals as such. Both bounds must be explicitly supported
// by the same clause, without resolving relative expressions or adding a zone.
var dateRange = regexp.MustCompile(`(?i)\bdal ([0-9]{2}/[0-9]{2}/[0-9]{4}) al ([0-9]{2}/[0-9]{2}/[0-9]{4})(?:[.;]|$)`)

func selectValidity(fields map[string]EvidenceSelection, owner verificationLiteral, m extraction.Measure) {
	if m.ValidFrom == nil || m.ValidUntil == nil || slices.Contains(m.IndeterminateFields, "valid_from") || slices.Contains(m.IndeterminateFields, "valid_until") {
		return
	}
	for _, c := range m.TemporalCandidates {
		if c.ConflictIdentity != nil {
			return
		}
	}
	matches := dateRange.FindAllStringSubmatchIndex(owner.Text, 2)
	if len(matches) != 1 {
		return
	}
	match := matches[0]
	from, until := owner.Text[match[2]:match[3]], owner.Text[match[4]:match[5]]
	start, e1 := time.Parse("02/01/2006", from)
	end, e2 := time.Parse("02/01/2006", until)
	if e1 != nil || e2 != nil || start.Year() == 0 || end.Before(start) || from != *m.ValidFrom || until != *m.ValidUntil {
		return
	}
	clause := owner.Text[match[0]:match[5]]
	for _, name := range []string{"valid_from", "valid_until"} {
		if !slices.ContainsFunc(m.Evidence, func(e extraction.Evidence) bool {
			return e.Field == name && e.ResourceURL == owner.Selection.ResourceURL &&
				(e.Page == nil && owner.Selection.Page == 0 || e.Page != nil && *e.Page == owner.Selection.Page) &&
				strings.Contains(cleanLiteral(e.Quote), clause) && strings.Contains(owner.Text, cleanLiteral(e.Quote))
		}) {
			return
		}
	}
	s := owner.Selection
	s.StartByte, s.EndByte = match[0], match[5]
	fields["validity"] = s
}
