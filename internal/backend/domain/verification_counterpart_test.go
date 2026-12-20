package domain

import (
	"slices"
	"strings"
	"testing"

	"github.com/Balestrino/italian-weather-alert/internal/backend/documents"
	"github.com/Balestrino/italian-weather-alert/internal/backend/registry"
)

func TestMunicipalArticleScope(t *testing.T) {
	cfg := registry.Configuration{
		Sections:  []string{"https://example.test/notices/archive?type=1"},
		Discovery: registry.Discovery{DocumentPathPrefixes: []string{"/notices/"}},
	}
	for path, want := range map[string]bool{
		"/notices/storm": true, "/notices/": false, "/notices/archive": false,
		"/notices/archive?page=2": false, "/outside/storm": false, "/notices/news?page=2": false,
	} {
		if municipalArticle(cfg, "https://example.test"+path) != want {
			t.Errorf("unexpected scope for %s", path)
		}
	}
}

func TestMunicipalTitleUsesOneHeadingAndPreservesEvidence(t *testing.T) {
	const markup = `<title>Archivio</title><script>noise</script><h1>Allerta <b>meteo</b> - Venerdì 18</h1><p>L’avviso…</p>`
	text, heading, err := verificationHTML(markup)
	if err != nil || text != "Archivio Allerta meteo - Venerdì 18 L’avviso…" || heading != "Allerta meteo - Venerdì 18" {
		t.Fatalf("text=%q heading=%q err=%v", text, heading, err)
	}
	for _, html := range []string{"<title>Notizia</title>", markup + "<h1>Seconda notizia</h1>", "<template><h1>Nascosto</h1></template>"} {
		if _, title, err := verificationHTML(html); err != nil || title != "" {
			t.Fatalf("unexpected heading %q err=%v", title, err)
		}
	}
	if noticeTypography.Replace("“L’avviso…” – Venerdì 18") != `"L'avviso..." - Venerdì 18` {
		t.Fatal("typographical variants should match")
	}
}

func TestMunicipalCounterpartsRequireConsistentEvidence(t *testing.T) {
	const title = "Allerta meteo - Venerdì 18"
	const pdf = "https://example.test/attached.pdf"
	body := strings.Repeat("Avviso completo. ", 6)
	doc := func(title, body string, urls ...string) *verificationDocument {
		d := &verificationDocument{notice: noticeText{title: title, body: body}}
		for _, url := range urls {
			d.Version.Resources = append(d.Version.Resources, documents.Reference{URL: url})
		}
		return d
	}
	candidate := doc(title, body, pdf)
	article := doc(title, "Testo "+body, pdf)
	repeatedTitle := doc(title, "seconda edizione")
	reusedPDF := doc("altra pubblicazione", "", pdf)
	differentDay := doc("Allerta meteo - Venerdì 19", title)
	missing := doc("", "", pdf)
	missing.Version.Resources[0].Missing = "forbidden"
	for _, tt := range []struct {
		name      string
		docs      []*verificationDocument
		want      *verificationDocument
		ambiguous bool
	}{
		{"heading and full body", []*verificationDocument{repeatedTitle, article}, article, false},
		{"shared PDF on two notices", []*verificationDocument{reusedPDF, article}, article, false},
		{"unique title", []*verificationDocument{differentDay, repeatedTitle}, repeatedTitle, false},
		{"unique shared PDF", []*verificationDocument{reusedPDF, missing}, reusedPDF, false},
		{"date differs and title only quoted", []*verificationDocument{differentDay, missing}, nil, false},
		{"conflicting title and PDF", []*verificationDocument{repeatedTitle, reusedPDF}, nil, true},
		{"tied articles", []*verificationDocument{article, doc(title, body, pdf)}, nil, true},
		{"identical headings only", []*verificationDocument{repeatedTitle, doc(title, "")}, nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for range 2 {
				matches := municipalCounterparts(*candidate, tt.docs)
				if (len(matches) > 1) != tt.ambiguous || (len(matches) == 1) != (tt.want != nil) || len(matches) == 1 && matches[0] != tt.want {
					t.Fatalf("got %d matches, want unique %v ambiguous %v", len(matches), tt.want != nil, tt.ambiguous)
				}
				slices.Reverse(tt.docs)
			}
		})
	}
}
