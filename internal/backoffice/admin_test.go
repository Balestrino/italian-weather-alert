package backoffice

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminBrowserBoundary(t *testing.T) {
	for _, test := range []struct {
		name, host, origin, fetch string
		allowed                   bool
	}{
		{"local CLI", "127.0.0.1:8081", "", "", true},
		{"localhost", "localhost:18081", "http://localhost:18081", "same-origin", true},
		{"IPv6", "[::1]:8081", "http://[::1]:8081", "same-origin", true},
		{"IPv6 default port", "[::1]", "http://[::1]", "same-origin", true},
		{"navigation", "127.0.0.1:18081", "", "none", true},
		{"remote Host", "alerts.example", "", "", false},
		{"rebound Host", "evil.example:8081", "http://evil.example:8081", "same-origin", false},
		{"lookalike Host", "localhost.evil.example:8081", "", "", false},
		{"container Host", "admin:8081", "", "", false},
		{"cross origin", "127.0.0.1:8081", "https://evil.example", "", false},
		{"public local port", "127.0.0.1:8081", "http://127.0.0.1:8080", "same-site", false},
		{"cross site without origin", "127.0.0.1:8081", "", "cross-site", false},
		{"opaque origin", "127.0.0.1:8081", "null", "", false},
		{"origin credentials", "127.0.0.1:8081", "http://user@127.0.0.1:8081", "", false},
		{"origin path", "127.0.0.1:8081", "http://127.0.0.1:8081/", "", false},
		{"wrong scheme", "127.0.0.1:8081", "https://127.0.0.1:8081", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			// A side effect behind the same boundary used by the admin router proves
			// rejected requests cannot reach future mutation handlers.
			for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
				calls := 0
				h := adminBoundary(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(204) }))
				r := httptest.NewRequest(method, "http://127.0.0.1:8081/admin/sources", nil)
				r.Host = test.host
				if test.origin != "" {
					r.Header.Set("Origin", test.origin)
				}
				r.Header.Set("Sec-Fetch-Site", test.fetch)
				r.Header.Set("X-Forwarded-Host", "localhost:8081")
				r.Header.Set("X-Forwarded-For", "127.0.0.1")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if test.allowed && (calls != 1 || w.Code != 204) || !test.allowed && (calls != 0 || w.Code != 403) {
					t.Fatalf("%s: status=%d handler calls=%d", method, w.Code, calls)
				}
				if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("Access-Control-Allow-Origin") != "" {
					t.Fatal("missing browser protection or exposed CORS")
				}
			}
		})
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1:8081/admin/sources", nil)
	r.Header.Add("Origin", "http://127.0.0.1:8081")
	r.Header.Add("Origin", "https://evil.example")
	if adminOriginMatches(r) {
		t.Fatal("multiple origins accepted")
	}
}

func TestPrivateAdminBoundary(t *testing.T) {
	const origin = "https://admin.example.test"
	for _, tc := range []struct {
		name, host, origin, fetch string
		allowed                   bool
	}{
		{"navigation", "admin.example.test", "", "none", true},
		{"form", "admin.example.test", origin, "same-origin", true},
		{"local", "127.0.0.1:8081", "http://127.0.0.1:8081", "same-origin", true},
		{"other private host", "other.example.test", "", "", false},
		{"wrong host port", "admin.example.test:8443", origin, "", false},
		{"wrong origin port", "admin.example.test", origin + ":8443", "", false},
		{"suffix attack", "admin.example.test.evil.example", "", "", false},
		{"wrong origin", "admin.example.test", "https://evil.example", "", false},
		{"cleartext origin", "admin.example.test", "http://admin.example.test", "", false},
		{"opaque origin", "admin.example.test", "null", "", false},
		{"origin path", "admin.example.test", origin + "/", "", false},
		{"cross-site", "admin.example.test", "", "cross-site", false},
		{"local origin on proxy", "admin.example.test", "http://localhost", "", false},
		{"proxy origin on local", "localhost", origin, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
				calls := 0
				h := adminBoundaryWithOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(204) }), origin)
				r := httptest.NewRequest(method, "http://127.0.0.1:8081/admin/sources", nil)
				r.Host = tc.host
				if tc.origin != "" {
					r.Header.Set("Origin", tc.origin)
				}
				r.Header.Set("Sec-Fetch-Site", tc.fetch)
				r.Header.Set("X-Forwarded-Host", "admin.example.test")
				r.Header.Set("X-Forwarded-Proto", "https")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if tc.allowed && (w.Code != 204 || calls != 1) || !tc.allowed && (w.Code != 403 || calls != 0) {
					t.Fatalf("%s: status=%d calls=%d", method, w.Code, calls)
				}
			}
		})
	}
	for _, configured := range []string{"", "https://*.example.test", "http://admin.example.test"} {
		h := adminBoundaryWithOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected access") }), configured)
		r := httptest.NewRequest("GET", origin+"/admin/", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	// Exercise both the main page and nested routes through the production router.
	h := HandlerWithAdministration(nil, AdminRuntime{PrivateOrigin: origin})
	for _, path := range []string{"/admin/", "/admin/status", "/health/live", "/admin/sources"} {
		r := httptest.NewRequest("GET", "http://admin.example.test"+path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		expected := 200
		if path == "/admin/sources" {
			expected = 503
		} // No registry configured in this test.
		if w.Code != expected {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	r := httptest.NewRequest("POST", origin+"/admin/sources", nil)
	r.Header.Add("Origin", origin)
	r.Header.Add("Origin", origin)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("duplicate origins accepted")
	}
}

func TestPrivateAdminMutationsBehindProxy(t *testing.T) {
	const host = "admin.example.test:8443"
	const origin = "https://" + host
	for _, tc := range []struct {
		contentType, body, accept string
	}{
		{"application/json", `{"actor":"operator","after_attempt":3}`, "application/json"},
		{"application/x-www-form-urlencoded", "actor=operator&after_attempt=3", "text/html"},
	} {
		t.Run(tc.accept, func(t *testing.T) {
			jobs := &relaunchFixture{}
			h := HandlerWithAdministration(nil, AdminRuntime{PrivateOrigin: origin, Jobs: jobs})
			for _, test := range []struct {
				host, origin, site string
				want               int
			}{
				{"admin.example.test", origin, "same-origin", 403},
				{host, "https://admin.example.test", "same-origin", 403},
				{host, origin, "cross-site", 403},
				{host, origin, "same-origin", 200},
			} {
				// TLS terminates at the proxy. The upstream sees plain HTTP.
				r := httptest.NewRequest("POST", "http://"+test.host+"/admin/jobs/9/relaunch", strings.NewReader(tc.body))
				r.Header.Set("Accept", tc.accept)
				r.Header.Set("Content-Type", tc.contentType)
				r.Header.Set("Origin", test.origin)
				r.Header.Set("Sec-Fetch-Site", test.site)
				r.Header.Set("X-Forwarded-Host", host)
				r.Header.Set("X-Forwarded-Proto", "https")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != test.want || (test.want == 403 && jobs.calls != 0) {
					t.Fatalf("%+v: status=%d mutations=%d", test, w.Code, jobs.calls)
				}
				if test.want == 200 && (jobs.calls != 1 || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.accept)) {
					t.Fatalf("unexpected success response: %s, mutations=%d", w.Header().Get("Content-Type"), jobs.calls)
				}
			}
		})
	}
}
