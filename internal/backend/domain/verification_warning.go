package domain

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// NoticeComparison is a diagnostic on a municipal republication. A search
// date and administrative mapping are never evidence supplied by the notice.
type NoticeComparison struct {
	SummaryDiffers      bool   `json:"summary_differs,omitempty"`
	StartDate           string `json:"lookup_start_date,omitempty"`
	Zone                string `json:"lookup_zone,omitempty"`
	Mapping             string `json:"mapping_id,omitempty"`
	Applicability       string `json:"mapping_applicability,omitempty"`
	Date                string `json:"lookup_date,omitempty"`
	YearFromPublication bool   `json:"year_from_publication,omitempty"`
	From                string `json:"from_clock,omitempty"`
	Until               string `json:"until_clock"`
	Result              string `json:"result"`
}

type warningClaim struct {
	fields      map[string]EvidenceSelection
	risk, level string
	start, end  time.Time
	search      NoticeComparison
}

const (
	noticeClock = `(?:[01]?[0-9]|2[0-3])[.:][0-5][0-9]`
	weekdayDay  = `(?:luned[ìíi]|marted[ìíi]|mercoled[ìíi]|gioved[ìíi]|venerd[ìíi]|sabato|domenica) [0-9]{1,2}`
	noticeDay   = weekdayDay + ` [a-z]+(?: [0-9]{4})?\b`
	minorRisk   = `idrogeologico *- *idraulico (?:al )?reticolo minore`
	noticeRisk  = `(?:temporali forti(?: con rischio ` + minorRisk + `)?|` + minorRisk + `|idraulico (?:al )?reticolo principale|vento|neve|ghiaccio|mareggiate)`
	colorClause = `(?P<level>giallo|arancione|rosso) `
	riskClause  = `per (?:rischio |per )?(?P<risk>` + noticeRisk + `)(?: e (?P<second>` + noticeRisk + `))?`
	timeClause  = `(?P<period>(?:dalle ore (?P<start>` + noticeClock + `)(?: di (?P<first>` + weekdayDay + `))? alle|fino alle) ore (?P<end>` + noticeClock + `) di (?P<day>` + noticeDay + `))`
)

var (
	zoneToken  = regexp.MustCompile(`[A-Za-z0-9]+`)
	simulation = regexp.MustCompile(`(?i)\b(?:esercitazion[ei]|simulazion[ei]|simulat[aoie]|fac[- ]?simile|esempio)\b`)
	// Match only explicitly announced clauses. A following clause can share
	// a color only when it is an immediate continuation of the same sentence.
	announcement = regexp.MustCompile(`(?i)(?:\bsi informa (?:la cittadinanza )?che (?:(?:è stata (?:aggiornata e )?(?:diramata|emessa|prorogata) (?:una (?:nuova )?|(?:un|l)['’] ?)|l['’])allerta meteo (?:con|di) |sono state diramate nuove allerta meteo con: )|(?:^|descrizione |della notizia )è stata diramata un[a]? nuova allerta meteo con )codice colore ` + colorClause + riskClause + `(?: tuttora in corso è stata prorogata|\. l['’]allerta è valida)? ` + timeClause)
	followUps    = []*regexp.Regexp{
		regexp.MustCompile(`(?i)^ e (?:con codice colore ` + colorClause + `)?` + riskClause + ` ` + timeClause),
		regexp.MustCompile(`(?i)^\. codice colore ` + colorClause + riskClause + ` ` + timeClause),
		regexp.MustCompile(`(?i)^\. si comunica inoltre che l['’]allerta meteo di codice colore ` + colorClause + riskClause + ` tuttora in corso è stata prorogata ` + timeClause),
		regexp.MustCompile(`(?i)^, mentre ` + timeClause + ` sarà in vigore l['’]allerta di colore ` + colorClause + riskClause + `\b`),
		regexp.MustCompile(`(?i)^\. si comunica inoltre che (?P<period>per la giornata di (?P<day>` + noticeDay + `) ?, resta attiva fino alle ore (?P<end>` + noticeClock + `)) l['’]allerta meteo di codice colore ` + colorClause + riskClause + `\b`),
	}
)

func warningValue(name, raw string) string {
	if name == "risk" {
		label := strings.TrimPrefix(strings.ToLower(cleanLiteral(raw)), "rischio ")
		switch {
		case strings.HasPrefix(label, "temporali forti"):
			return "thunderstorms"
		case strings.HasPrefix(label, "idrogeologico") && strings.HasSuffix(label, "reticolo minore"):
			return "minor_network_hydro"
		case strings.HasPrefix(label, "idraulico") && strings.HasSuffix(label, "reticolo principale"):
			return "main_network_hydraulic"
		default:
			return normalizedField(name, label)
		}
	}
	return normalizedField(name, raw)
}

func warningDay(raw, published string) (time.Time, bool) {
	p := strings.Fields(strings.ToLower(raw))
	if len(p) != 3 && len(p) != 4 {
		return time.Time{}, false
	}
	var month time.Month
	for i, m := range strings.Fields("gennaio febbraio marzo aprile maggio giugno luglio agosto settembre ottobre novembre dicembre") {
		if p[2] == m {
			month = time.Month(i + 1)
		}
	}
	day, _ := strconv.Atoi(p[1])
	if month == 0 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	weekday := strings.NewReplacer("ì", "i", "í", "i").Replace(p[0])
	valid := func(d time.Time) bool {
		return d.Month() == month && d.Day() == day && strings.Fields("domenica lunedi martedi mercoledi giovedi venerdi sabato")[d.Weekday()] == weekday
	}
	if len(p) == 4 {
		year, _ := strconv.Atoi(p[3])
		d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		if year > 0 && valid(d) {
			return d, false
		}
	} else if date, err := time.Parse(time.DateOnly, published); err == nil {
		// Restrict discovery to the bulletin horizon. Do not copy the year
		// into the candidate's validity, including at the December boundary.
		for delta := 0; delta <= 2; delta++ {
			if d := date.AddDate(0, 0, delta); valid(d) {
				return d, true
			}
		}
	}
	return time.Time{}, false
}

func warningClaims(literal verificationLiteral, published string) []warningClaim {
	if simulation.MatchString(literal.Text) {
		return nil
	}
	// The CMS summary can compress several windows into a single sentence.
	// Prefer detailed clauses, retaining a signal for inconsistent summaries.
	const marker = "A cura di Descrizione "
	prefix, body, ok := strings.Cut(literal.Text, marker)
	if !ok {
		return warningPassages(literal, published)
	}
	detail := literal
	detail.Text = body
	detail.Selection.StartByte = len(prefix) + len(marker)
	claims := warningPassages(detail, published)
	literal.Text = prefix
	summary := warningPassages(literal, published)
	if len(claims) == 0 {
		return summary
	}
	for _, s := range summary {
		found := false
		for _, c := range claims {
			if c.risk == s.risk && c.level == s.level && c.start.Equal(s.start) && c.end.Equal(s.end) {
				found = true
				break
			}
		}
		if !found {
			for i := range claims {
				claims[i].search.SummaryDiffers = true
			}
			break
		}
	}
	return claims
}

func warningPassages(literal verificationLiteral, published string) []warningClaim {
	text := literal.Text
	var claims []warningClaim
	seen := map[string]bool{}
	for _, first := range announcement.FindAllStringSubmatchIndex(text, -1) {
		re, match, offset := announcement, first, 0
		var color EvidenceSelection
		for match != nil {
			span := func(name string) EvidenceSelection {
				i := re.SubexpIndex(name) * 2
				if i < 0 || match[i] < 0 {
					return EvidenceSelection{}
				}
				s := literal.Selection
				s.StartByte, s.EndByte = offset+match[i], offset+match[i+1]
				return s
			}
			raw := func(s EvidenceSelection) string { return text[s.StartByte:s.EndByte] }
			if s := span("level"); s.EndByte != 0 {
				color = s
			}
			base := warningClaim{level: warningValue("level", raw(color))}
			base.setWindow(published, raw(span("day")), raw(span("first")), raw(span("start")), raw(span("end")))
			for _, name := range []string{"risk", "second"} {
				risk := span(name)
				if risk.EndByte == 0 {
					continue
				}
				claim := base
				claim.risk = warningValue("risk", raw(risk))
				period := span("period")
				key := claim.risk + "|" + claim.level + "|" + strings.ToLower(raw(period))
				if seen[key] {
					continue
				}
				seen[key] = true
				claim.fields = map[string]EvidenceSelection{"level": color, "risk": risk, "validity": period}
				for name, s := range claim.fields {
					s.StartByte += literal.Selection.StartByte
					s.EndByte += literal.Selection.StartByte
					claim.fields[name] = s
				}
				claims = append(claims, claim)
			}
			offset += match[1]
			for _, next := range followUps {
				re, match = next, next.FindStringSubmatchIndex(text[offset:])
				if match != nil {
					break
				}
			}
		}
	}
	return claims
}

func (c *warningClaim) setWindow(published, dayText, first, start, end string) {
	day, inferred := warningDay(dayText, published)
	from := day
	if first != "" {
		// Both weekdays and day numbers must agree with the shared month.
		month := strings.Fields(dayText)[2]
		from, _ = warningDay(first+" "+month+" "+strconv.Itoa(day.Year()), "")
	}
	instant := func(d time.Time, raw string) (time.Time, string) {
		if raw == "" {
			return time.Time{}, ""
		}
		clock, err := time.Parse("15:04", strings.Replace(raw, ".", ":", 1))
		if err != nil {
			return time.Time{}, ""
		}
		value, err := EuropeRomeInstant(raw, d.Year(), d.Month(), d.Day(), clock.Hour(), clock.Minute(), "Municipal clock used for CFR lookup only")
		if err != nil || d.IsZero() {
			return time.Time{}, clock.Format("15:04")
		}
		return *value.Instant, clock.Format("15:04")
	}
	c.start, c.search.From = instant(from, start)
	c.end, c.search.Until = instant(day, end)
	if c.end.IsZero() || start != "" && (c.start.IsZero() || !c.end.After(c.start)) {
		return
	}
	if start != "" {
		c.search.StartDate = from.Format(time.DateOnly)
	}
	c.search.Date = day.Format(time.DateOnly)
	c.search.YearFromPublication = inferred
}
