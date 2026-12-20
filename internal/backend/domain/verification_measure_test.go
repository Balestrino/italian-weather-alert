package domain

import (
	"testing"

	"github.com/Balestrino/italian-weather-alert/internal/backend/extraction"
)

func TestAutomaticMeasureOCROffsetsAndSharedSubject(t *testing.T) {
	const url = "https://fixture.example/act.pdf"
	const text = "L’avviso. **Il ponte sull’Isola sarà chiuso** da febbraio per circa due mesi."
	page := 2
	literal := verificationLiteral{Text: text, Selection: EvidenceSelection{ResourceURL: url, Page: page, OCRRunID: 7}}
	d := verificationDocument{Texts: []verificationLiteral{literal}}
	full := "ponte sull'Isola"
	evidence := func(field string) extraction.Evidence {
		return extraction.Evidence{Field: field, ResourceURL: url, Page: &page, Quote: "Il ponte sull'Isola sarà chiuso da febbraio per circa due mesi"}
	}
	a := extraction.Measure{Subject: "ponte", Place: &full, Kind: "closure", Evidence: []extraction.Evidence{evidence("kind"), evidence("subject"), evidence("place")}}
	b := extraction.Measure{Subject: full, Kind: "closure", Evidence: []extraction.Evidence{evidence("kind"), evidence("subject")}}
	selected, matched, _ := municipalMeasure(a, []extraction.Measure{b})
	if matched == nil || selected.Subject != full || matched.Place != nil || a.Subject != "ponte" {
		t.Fatal("shared passage missed or extraction modified")
	}
	fields := measureSelectors(d, selected)
	if len(fields) != 3 {
		t.Fatal(fields)
	}
	for k, want := range map[string]string{"subject": "ponte sull’Isola", "place": "ponte sull’Isola", "kind": "chiuso"} {
		s := fields[k]
		if s.OCRRunID != 7 || s.Page != page || text[s.StartByte:s.EndByte] != want {
			t.Fatal(k, s)
		}
	}
	if measureValue("subject", full) != measureValue("subject", "ponte sull’Isola") || measureValue("kind", "chiuso") != "closure" {
		t.Fatal("normalization")
	}
	b.Evidence[1].ResourceURL += ".other"
	if _, m, _ := municipalMeasure(a, []extraction.Measure{b}); m != nil {
		t.Fatal("borrowed subject from another PDF")
	}
	literal.Selection.Page++
	if len(measureSelectors(verificationDocument{Texts: []verificationLiteral{literal}}, a)) != 0 {
		t.Fatal("wrong OCR page")
	}
}

func TestAutomaticMeasurePlaceCompatibility(t *testing.T) {
	place, other := "via Nuova", "via Antica"
	a := extraction.Measure{Kind: "closure", Subject: "sottopasso di via Nuova"}
	b := extraction.Measure{Kind: "reopening", Subject: a.Subject, Place: &place}
	if _, m, _ := municipalMeasure(a, []extraction.Measure{b}); m == nil || m.Kind != "reopening" {
		t.Fatal("opposite action hidden")
	}
	if _, m, reason := municipalMeasure(a, []extraction.Measure{b, a}); m != nil || reason != "municipal_measure_ambiguous" {
		t.Fatal("tie resolved by action")
	}
	a.Place = &other
	if _, m, _ := municipalMeasure(a, []extraction.Measure{b}); m != nil {
		t.Fatal("inconsistent places")
	}
	a.Place = nil
	place = "via Nuov"
	if _, m, _ := municipalMeasure(a, []extraction.Measure{b}); m != nil {
		t.Fatal("partial place")
	}
}

func TestAutomaticActEditionAndValidity(t *testing.T) {
	from, until := "04/10/2026", "05/10/2026"
	const clause = "dal 04/10/2026 al 05/10/2026"
	literal := verificationLiteral{Text: "Ordinanza n° 12/2026 del 3/10/2026. Chiusura del ponte " + clause + "."}
	m := extraction.Measure{Subject: "ponte", ValidFrom: &from, ValidUntil: &until, Evidence: []extraction.Evidence{
		{Field: "subject", Quote: "Chiusura del ponte"}, {Field: "valid_from", Quote: clause}, {Field: "valid_until", Quote: clause},
	}}
	selectFields := func() map[string]EvidenceSelection {
		return measureSelectors(verificationDocument{Texts: []verificationLiteral{literal}}, m)
	}
	fields := selectFields()
	for k, want := range map[string]string{"reference": "ordinanza 12/2026", "edition": "2026-10-03", "validity": clause} {
		s := fields[k]
		if got := measureValue(k, literal.Text[s.StartByte:s.EndByte]); got != want {
			t.Errorf("%s = %q", k, got)
		}
	}
	m.TemporalCandidates = []extraction.TemporalCandidate{{Field: "valid_until", ConflictIdentity: &until}}
	if _, ok := selectFields()["validity"]; ok {
		t.Fatal("temporal conflict")
	}
	m.TemporalCandidates = nil
	m.Evidence = m.Evidence[:2]
	if _, ok := selectFields()["validity"]; ok {
		t.Fatal("missing bound evidence")
	}
	for _, prefix := range []string{
		"Ordinanza n° 12 del 03/10/2026 e ordinanza n. 11 del 03/10/2026",
		"Ordinanza n. 11 del 03/10/2026 e ordinanza numero 12",
		"Revoca dell’ordinanza n. 11 del 03/10/2026",
		"Ordinanza n.º 12 del 31/02/2026",
		"Ordinanza 11. Pubblicato il 03/10/2026",
	} {
		literal.Text = prefix + ". Chiusura del ponte."
		f := selectFields()
		if len(f) != 1 || f["subject"].EndByte == 0 {
			t.Errorf("%s selected %v", prefix, f)
		}
	}
}

func TestAutomaticMeasureComparisonReasons(t *testing.T) {
	a := ChannelEvidence{Fields: map[string]VerifiedField{"reference": {Value: "ordinanza 7"}, "edition": {Value: "2026-01-03"}}}
	b := ChannelEvidence{Fields: map[string]VerifiedField{}}
	if got := measureComparisonReason("platform_no_extracted_measure", ChannelEvidence{}, b); got != "platform_no_extracted_measure" {
		t.Fatal(got)
	}
	b.Fields["reference"] = a.Fields["reference"]
	if got := measureComparisonReason("municipal_measure_matched", a, b); got != "act_edition_missing" {
		t.Fatal(got)
	}
	b.Fields["edition"] = VerifiedField{Value: "2026-01-04"}
	if got := measureComparisonReason("municipal_measure_matched", a, b); got != "act_edition_different" {
		t.Fatal(got)
	}
}

func TestAutomaticRepeatedMeasurePassages(t *testing.T) {
	const quote = "Il passaggio è chiuso"
	literal := verificationLiteral{Text: "Ordinanza 7 del 01/02/2026. " + quote, Selection: EvidenceSelection{ResourceURL: "fixture", JSONPointer: "/contenuto"}}
	summary := literal
	summary.Selection.JSONPointer = "/descrizione"
	summary.Text = quote
	page := literal
	page.Selection.JSONPointer = ""
	page.Text += ". " + quote
	m := extraction.Measure{Subject: "passaggio", Kind: "closure", Evidence: []extraction.Evidence{
		{Field: "kind", Quote: quote, ResourceURL: "fixture"}, {Field: "subject", Quote: quote, ResourceURL: "fixture"},
	}}
	for _, texts := range [][]verificationLiteral{{literal, summary}, {page}} {
		f := measureSelectors(verificationDocument{Texts: texts}, m)
		if len(f) != 2 || f["subject"].EndByte == 0 || f["kind"].EndByte == 0 || f["subject"].JSONPointer != texts[0].Selection.JSONPointer {
			t.Fatal(f)
		}
	}
}
