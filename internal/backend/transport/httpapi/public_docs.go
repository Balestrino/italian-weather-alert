package httpapi

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"net/http"
	"regexp"

	contract "github.com/Balestrino/italian-weather-alert/api/public"
)

//go:embed public_docs.html
var publicDocumentation []byte

var (
	documentationBundle      = regexp.MustCompile(`<script src="(https://[^"]+)" integrity="sha384-[A-Za-z0-9+/]{64}" crossorigin="anonymous"></script>`)
	documentationInitializer = regexp.MustCompile(`(?s)<script>(.*?)</script>`)
	publicDocumentationCSP   = documentationPolicy(publicDocumentation)
)

// documentationPolicy derives the page's content security policy from the
// embedded page itself, so the allowed scripts cannot drift from the markup:
// the one integrity-pinned third-party bundle, by exact URL, and the inline
// initializer, by hash. The bundle injects its own styles, uses the system font
// stack and reads the same-origin contract; nothing else is permitted.
func documentationPolicy(page []byte) string {
	bundle := documentationBundle.FindSubmatch(page)
	initializer := documentationInitializer.FindSubmatch(page)
	if bundle == nil || initializer == nil {
		panic("public documentation page must pin one external bundle with an integrity digest and one inline initializer")
	}
	digest := sha256.Sum256(initializer[1])
	return "default-src 'none'; script-src " + string(bundle[1]) + " 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) + "'; " +
		"style-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; " +
		"frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
}

func publicDocumentationRoutes(mux *http.ServeMux) {
	for path, asset := range map[string]struct {
		contentType string
		body        []byte
		policy      string
	}{
		"/docs":                  {"text/html; charset=utf-8", publicDocumentation, publicDocumentationCSP},
		"/openapi.json":          {"application/json", contract.OpenAPI, ""},
		"/contratto.schema.json": {"application/schema+json", contract.Schema, ""},
	} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", asset.contentType)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "no-cache")
			if asset.policy != "" {
				w.Header().Set("Content-Security-Policy", asset.policy)
				w.Header().Set("Referrer-Policy", "no-referrer")
			}
			_, _ = w.Write(asset.body)
		})
	}
	mux.HandleFunc("GET /docs/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs", http.StatusPermanentRedirect)
	})
}
