package domain

import (
	"strings"

	"github.com/Balestrino/italian-weather-alert/internal/backend/registry"
)

// Retained listings repeat titles and excerpts from several notices.
func municipalArticle(cfg registry.Configuration, raw string) bool {
	path, _, _ := strings.Cut(raw, "?")
	for _, section := range cfg.Sections {
		base, _, _ := strings.Cut(section, "?")
		if path == base {
			return false
		}
	}
	return len(cfg.Discovery.DocumentPathPrefixes) == 0 || cfg.Discovery.MatchesDocumentURL(raw)
}

// Only for discovery. Evidence selectors must still address the literal text.
type noticeText struct {
	title, body string
}

var noticeTypography = strings.NewReplacer(
	"’", "'", "‘", "'", "“", `"`, "”", `"`, "…", "...", " – ", " - ",
)

// Each matching title, complete body or shared resource constrains the
// choice. A repeated title can be disambiguated by a complete body, but
// conflicting signals and ties cannot be resolved by order or recency.
func municipalCounterparts(candidate verificationDocument, docs []*verificationDocument) []*verificationDocument {
	matched := make(map[*verificationDocument]int)
	signals := 0
	consider := func(matches func(*verificationDocument) bool) {
		found := false
		for _, doc := range docs {
			if matches(doc) {
				matched[doc]++
				found = true
			}
		}
		if found {
			signals++
		}
	}
	if title := candidate.notice.title; len(title) > 20 {
		consider(func(doc *verificationDocument) bool { return doc.notice.title == title })
	}
	if body := candidate.notice.body; len(body) > 80 {
		consider(func(doc *verificationDocument) bool { return strings.Contains(doc.notice.body, body) })
	}
	for _, resource := range candidate.Version.Resources {
		if resource.Missing != "" || resource.URL == "" {
			continue
		}
		consider(func(doc *verificationDocument) bool {
			for _, other := range doc.Version.Resources {
				if other.Missing == "" && other.URL == resource.URL {
					return true
				}
			}
			return false
		})
	}
	var common []*verificationDocument
	for doc, n := range matched {
		if n == signals {
			common = append(common, doc)
		}
	}
	if len(common) == 0 {
		// Return conflicting documents together to preserve the ambiguity.
		for doc := range matched {
			common = append(common, doc)
		}
	}
	return common
}
