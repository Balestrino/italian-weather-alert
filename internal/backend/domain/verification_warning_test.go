package domain

import (
	"strings"
	"testing"
)

const sampleAlert = "Si informa che è stata diramata un’allerta meteo con codice colore GIALLO per rischio VENTO dalle ore 08.00 alle ore 18.00 di Lunedì 13 Aprile"
const sampleEdition = `<h1>BOLLETTINO DI VALUTAZIONE DELLE CRITICITÀ</h1>
<p>Emissione di Domenica, 12 Aprile 2026, ore 12.48</p>
<table><tr><th>ZONE DI ALLERTA</th><th>RISCHIO</th><th>TEMPI</th><th>CRITICITÀ</th></tr>
<tr><td>A3, A4</td><td>RISCHIO VENTO</td><td>dalle ore 08.00 alle ore 18.00 di Lunedì, 13 Aprile 2026</td><td>GIALLO</td></tr></table>`

func TestWarningClausesKeepSeparateLiteralEvidence(t *testing.T) {
	const detail = "Si informa che è stata diramata una nuova allerta meteo con codice colore GIALLO per rischio IDROGEOLOGICO - IDRAULICO AL RETICOLO MINORE dalle ore 0.00 alle ore 12.00 di Lunedì 13 Aprile e per TEMPORALI FORTI con rischio IDROGEOLOGICO-IDRAULICO RETICOLO MINORE dalle ore 12.00 alle ore 23.59 di Lunedì 13 Aprile."
	text := "Novità " + sampleAlert + " A cura di Descrizione " + detail
	claims := warningClaims(verificationLiteral{Text: text}, "2026-04-12")
	if len(claims) != 2 || claims[0].risk != RiskMinorNetworkHydro || claims[1].risk != RiskThunderstorms || claims[0].search.From != "00:00" || claims[1].search.From != "12:00" {
		t.Fatal(claims)
	}
	for _, c := range claims {
		if !c.search.SummaryDiffers || !c.search.YearFromPublication || c.search.Date != "2026-04-13" || c.level != "yellow" {
			t.Fatal(c)
		}
		for name, s := range c.fields {
			if s.StartByte < strings.Index(text, detail) || !strings.Contains(detail, text[s.StartByte:s.EndByte]) {
				t.Fatal(name, s)
			}
		}
	}
	if c := warningClaims(verificationLiteral{Text: sampleAlert + ". " + sampleAlert}, "2026-04-12"); len(c) != 1 {
		t.Fatal(c)
	}
}

func TestWarningEndOnlyAndMultipleDays(t *testing.T) {
	const notice = "Si informa che è stata prorogata l'allerta meteo con codice colore ARANCIONE per TEMPORALI FORTI fino alle ore 6.00 di Lunedì 13 Aprile, mentre fino alle ore 16.00 di Lunedì 13 Aprile sarà in vigore l'allerta di colore GIALLO per rischio VENTO."
	c := warningClaims(verificationLiteral{Text: notice}, "2026-04-12")
	if len(c) != 2 || c[0].level != "orange" || c[0].search.Until != "06:00" || c[1].level != "yellow" || c[1].search.Until != "16:00" || !c[1].start.IsZero() || c[1].search.From != "" {
		t.Fatal(c)
	}
	multi := strings.Replace(sampleAlert, "08.00 alle", "21.00 di Domenica 12 alle", 1)
	c = warningClaims(verificationLiteral{Text: multi}, "2026-04-12")
	if len(c) != 1 || c[0].search.StartDate != "2026-04-12" || c[0].search.Date != "2026-04-13" {
		t.Fatal(c)
	}
}

func TestWarningRequiresUnambiguousClocksAndDate(t *testing.T) {
	for _, text := range []string{
		"Esercitazione. " + sampleAlert,
		strings.Replace(sampleAlert, "è stata", "non è stata", 1),
		strings.Replace(sampleAlert, "08.00", "25:00", 1),
		strings.Replace(sampleAlert, "VENTO", "INCENDIO", 1),
	} {
		if len(warningClaims(verificationLiteral{Text: text}, "2026-04-12")) > 0 {
			t.Fatal(text)
		}
	}
	for _, text := range []string{
		strings.Replace(sampleAlert, "Lunedì", "Martedì", 1),
		strings.Replace(sampleAlert, "08.00", "19:00", 1),
		strings.Replace(sampleAlert, "13 Aprile", "31 Aprile", 1),
		strings.Replace(sampleAlert, "08.00", "02.30", 1) + " 2027",
		strings.Replace(strings.Replace(sampleAlert, "08.00", "02.30", 1), "Lunedì 13 Aprile", "Domenica 25 Ottobre 2026", 1),
	} {
		c := warningClaims(verificationLiteral{Text: text}, "2026-04-12")
		if len(c) != 1 || c[0].search.Date != "" {
			t.Fatal(text, c)
		}
	}
}

func TestWarningMatchesHistoricalRowWithoutChoosingByColorOrRecency(t *testing.T) {
	c := warningClaims(verificationLiteral{Text: sampleAlert}, "2026-04-12")[0]
	base := VerificationCheck{State: "missing"}
	lookup := func(raw string, id int64) []warningRow {
		return criticalityRows([]byte(raw), id, "https://regional.example", "A4", "2026-04-13")
	}
	rows := lookup(sampleEdition, 1)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	if len(criticalityRows([]byte(sampleEdition), 2, "url", "A5", "2026-04-13")) != 0 {
		t.Fatal("other zone")
	}
	if len(criticalityRows([]byte(sampleEdition), 2, "url", "A4", "2026-04-14")) != 0 {
		t.Fatal("other day")
	}
	if m := compareWarning(c, base, append(rows, lookup(sampleEdition, 2)...)); m.Reason != "notice_fields_agree" || m.VersionID != 1 || len(m.Fields) != 6 {
		t.Fatal(m)
	}
	diff := lookup(strings.Replace(sampleEdition, "GIALLO", "ROSSO", 1), 3)
	if m := compareWarning(c, base, append(rows, diff...)); m.State != "unavailable" || m.VersionID != 0 {
		t.Fatal(m)
	}
	if m := compareWarning(c, base, append(rows, lookup(strings.Replace(sampleEdition, "12.48", "14.48", 1), 4)...)); m.State != "unavailable" {
		t.Fatal(m)
	}
	if m := compareWarning(c, base, diff); m.Reason != "notice_level_differs" {
		t.Fatal(m)
	}
	c.risk = RiskMinorNetworkHydro
	if m := compareWarning(c, base, rows); m.Reason != "notice_risk_differs" {
		t.Fatal(m)
	}
	if m := compareWarning(c, base, nil); m.State != "missing" {
		t.Fatal(m)
	}
}
