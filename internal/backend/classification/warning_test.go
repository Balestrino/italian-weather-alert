package classification

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const exampleWarning = "Si informa che è stata diramata un’allerta meteo con codice colore ARANCIONE per rischio VENTO dalle ore 8.00 alle ore 20.30"
const footerNegative = `{"relevant":false,"reason_code":"not_relevant","evidence_quote":"Ufficio comunicazione"}`

func warningContent(text string) Content {
	text += ". Ufficio comunicazione"
	return Content{Text: text, Complete: true, Sections: []ContentSection{{Role: "original", Text: text}}}
}

func TestExplicitWarningSurvivesNegativeFooterDecision(t *testing.T) {
	for _, warning := range []string{
		exampleWarning,
		"Si informa la cittadinanza che è stata emessa una nuova ALLERTA METEO con codice colore GIALLO per rischio IDROGEOLOGICO - IDRAULICO AL RETICOLO MINORE dalle ore 0.00 alle ore 18.59",
		"Si informa che è stata prorogata l'allerta meteo con codice colore rosso per rischio temporali forti dalle ore 09:00 alle ore 23:59",
	} {
		c := warningContent("Novità. " + warning + " di venerdì")
		results, adapter, _ := runFixture(t, "<main>"+c.Text+"</main>", json.RawMessage(`{}`), footerNegative)
		r := results.value
		if len(adapter.requests) != 1 || r == nil || r.Relevant == nil || !*r.Relevant || r.ReasonCode != "regional_warning" || r.EvidenceQuote != warning || len(r.Segments) != 1 || r.Segments[0].EvidenceQuote != warning {
			t.Fatalf("unrecognized warning or lost evidence: %+v", r)
		}
		local, err := ParseLocalDecision(footerNegative, c)
		if err != nil || local.EvidenceQuote != warning || !local.Relevant {
			t.Fatal(local, err)
		}
		legacy, err := ParseLegacyDecision(footerNegative, c)
		if err != nil || legacy.Relevant {
			t.Fatal(legacy, err)
		}
	}
}

func TestWarningRequiresAnExplicitOriginalPassage(t *testing.T) {
	for _, text := range []string{
		"Incontro sul tema allerta meteo. Codice colore GIALLO per rischio VENTO dalle ore 8.00 alle ore 20.30",
		strings.Replace(exampleWarning, "è stata", "non è stata", 1),
		strings.Replace(exampleWarning, "diramata", "revocata", 1),
		strings.Replace(exampleWarning, "ARANCIONE", "VERDE", 1),
		strings.Replace(exampleWarning, "VENTO", "INCENDIO", 1),
		strings.Replace(exampleWarning, "8.00", "28.00", 1),
		strings.Replace(exampleWarning, "20.30", "20.301", 1),
		strings.Split(exampleWarning, " dalle")[0],
		"Esercitazione. " + exampleWarning,
	} {
		if d, err := ParseDecision(footerNegative, warningContent(text)); err != nil || d.Relevant {
			t.Errorf("%q: %+v %v", text, d, err)
		}
	}
	for _, change := range []func(*Content){
		func(c *Content) { c.Complete = false },
		func(c *Content) { c.Sections[0].Role = "attachment" },
		func(c *Content) { c.Sections[0].Page = 1 },
		func(c *Content) { c.Sections[0].JSONScalars = []JSONScalar{{Pointer: "/text"}} },
	} {
		c := warningContent(exampleWarning)
		change(&c)
		if d, err := ParseDecision(footerNegative, c); err != nil || d.Relevant {
			t.Fatal(d, err)
		}
	}
	c := warningContent(exampleWarning)
	if _, err := ParseDecision(strings.Replace(footerNegative, "Ufficio comunicazione", "inventato", 1), c); err == nil {
		t.Fatal("invalid provider evidence rescued")
	}
	positive := `{"relevant":true,"reason_code":"weather_operational_update","evidence_quote":"rischio VENTO"}`
	if d, err := ParseDecision(positive, c); err != nil || d.ReasonCode != "weather_operational_update" {
		t.Fatal(d, err)
	}
}

func TestWarningDoesNotReuseNegativeDecision(t *testing.T) {
	c := warningContent(exampleWarning)
	segments, err := SegmentContent(7, c)
	if err != nil {
		t.Fatal(err)
	}
	relevant := false
	old := Result{Relevant: &relevant, Status: "classified", ContentComplete: true, Segments: []SegmentResult{{Ordinal: 1, Total: 1, Role: "original", EndByte: len(c.Text), ReasonCode: "not_relevant", EvidenceQuote: "Ufficio comunicazione"}}}
	if _, ok := RemapResult(old, segments, c, 42, 7, time.Now()); ok {
		t.Fatal("stale negative reused")
	}
}
