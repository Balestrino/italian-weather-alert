package httpapi

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/Balestrino/italian-weather-alert/internal/backoffice"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestPublicDocumentation(t *testing.T) {
	public := Handler(nil)
	for path, contentType := range map[string]string{
		"/docs": "text/html", "/openapi.json": "application/json", "/contratto.schema.json": "application/schema+json",
	} {
		w := httptest.NewRecorder()
		public.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), contentType) {
			t.Fatalf("%s: status=%d, content-type=%s", path, w.Code, w.Header().Get("Content-Type"))
		}
		if path != "/docs" && !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s is not valid JSON", path)
		}
		for _, admin := range []http.Handler{backoffice.Handler(nil), backoffice.AuthenticatedHandler(nil, backoffice.AdminRuntime{}, "fixture")} {
			w = httptest.NewRecorder()
			req := httptest.NewRequest("GET", "http://127.0.0.1:8081"+path, nil)
			req.SetBasicAuth("admin", "fixture")
			admin.ServeHTTP(w, req)
			if w.Code != http.StatusNotFound {
				t.Fatalf("admin exposes %s: %d", path, w.Code)
			}
		}
		w = httptest.NewRecorder()
		public.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST %s: %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	public.ServeHTTP(w, httptest.NewRequest("GET", "/docs/", nil))
	if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != "/docs" {
		t.Fatal("documentation trailing slash does not redirect")
	}
}

// The documentation page may execute only the integrity-pinned third-party
// bundle and its own initializer; the policy is derived from the page.
func TestPublicDocumentationScriptIntegrityAndPolicy(t *testing.T) {
	public := Handler(nil)
	w := httptest.NewRecorder()
	public.ServeHTTP(w, httptest.NewRequest("GET", "/docs", nil))
	body := w.Body.String()
	external := regexp.MustCompile(`<script[^>]*\ssrc="([^"]+)"[^>]*>`).FindAllStringSubmatch(body, -1)
	if len(external) != 1 {
		t.Fatalf("documentation page must load exactly one external script: %v", external)
	}
	tag, source := external[0][0], external[0][1]
	if !regexp.MustCompile(`^https://cdn\.jsdelivr\.net/npm/@scalar/api-reference@\d+\.\d+\.\d+/dist/browser/standalone\.js$`).MatchString(source) {
		t.Fatalf("external script is not pinned to an exact version: %s", source)
	}
	if !regexp.MustCompile(`\sintegrity="sha384-[A-Za-z0-9+/]{64}"`).MatchString(tag) || !strings.Contains(tag, `crossorigin="anonymous"`) {
		t.Fatalf("external script lacks a subresource integrity digest: %s", tag)
	}
	inline := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(body, -1)
	if len(inline) != 1 {
		t.Fatalf("documentation page must have exactly one inline initializer: %d", len(inline))
	}
	digest := sha256.Sum256([]byte(inline[0][1]))
	policy := w.Header().Get("Content-Security-Policy")
	wantScripts := "script-src " + source + " 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) + "';"
	for _, required := range []string{"default-src 'none';", wantScripts, "connect-src 'self';", "frame-ancestors 'none'", "base-uri 'none'"} {
		if !strings.Contains(policy, required) {
			t.Errorf("content security policy lacks %q: %s", required, policy)
		}
	}
	scripts := policy[strings.Index(policy, "script-src"):]
	scripts = scripts[:strings.Index(scripts, ";")]
	for _, forbidden := range []string{"'unsafe-inline'", "'unsafe-eval'", "*", "https://cdn.jsdelivr.net "} {
		if strings.Contains(scripts+" ", forbidden) {
			t.Errorf("script policy permits %s: %s", forbidden, scripts)
		}
	}
	if !strings.Contains(body, `href="/openapi.json"`) {
		t.Error("documentation page lost its plain link to the contract")
	}
	for _, path := range []string{"/openapi.json", "/contratto.schema.json"} {
		w = httptest.NewRecorder()
		public.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Header().Get("Content-Security-Policy") != "" || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s changed: status=%d policy=%q", path, w.Code, w.Header().Get("Content-Security-Policy"))
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a page without an integrity digest was accepted")
		}
	}()
	documentationPolicy([]byte(`<script src="https://cdn.jsdelivr.net/x.js"></script><script>x()</script>`))
}
