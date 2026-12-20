package classification

import "regexp"

// This is a relevance check only. A municipal republication cannot establish
// the originating bulletin, its zone, or any interval of public validity.
const warningClock = `(?:[01]?[0-9]|2[0-3])[.:][0-5][0-9]`

var warningAnnouncement = regexp.MustCompile(
	`(?i)\bsi informa (?:la cittadinanza )?che è stata (?:diramata|emessa|prorogata) ` +
		`(?:una (?:nuova )?|(?:un|l)['’])allerta meteo con codice colore (?:giallo|arancione|rosso) ` +
		`per rischio (?:idrogeologico(?: - idraulico al reticolo minore)?|idraulico(?: al reticolo minore)?|vento|temporali(?: forti)?|neve|ghiaccio|mareggiate) ` +
		`dalle ore ` + warningClock + ` alle ore ` + warningClock + `\b`)

var simulatedWarning = regexp.MustCompile(`(?i)\b(?:esercitazion[ei]|simulazion[ei]|simulat[aoie]|fac[- ]?simile|esempio)\b`)

func explicitWarningEvidence(content Content) string {
	if !content.Complete || len(content.Sections) != 1 {
		return ""
	}
	section := content.Sections[0]
	if section.Role != "original" || section.Page != 0 || len(section.JSONScalars) != 0 || section.Text != content.Text {
		return ""
	}
	quote := warningAnnouncement.FindString(section.Text)
	if quote == "" || simulatedWarning.MatchString(section.Text) {
		return ""
	}
	return quote
}
