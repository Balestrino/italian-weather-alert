package backoffice

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Balestrino/italian-weather-alert/internal/backend/health"
)

// HandlerWithAdministration isolates handler tests from the login middleware.
func HandlerWithAdministration(checks map[string]health.Check, runtime AdminRuntime) http.Handler {
	return adminBoundaryWithOrigin(administration(checks, runtime), runtime.PrivateOrigin)
}

func TestAdminAuthentication(t *testing.T) {
	const private = "https://admin.example.test"
	const local = "http://127.0.0.1:8081"
	h := AuthenticatedHandler(nil, AdminRuntime{PrivateOrigin: private}, "fixture")
	for _, tc := range []struct {
		method, url, user, password, origin string
		want                                int
	}{
		{"GET", local + "/admin/status", "", "", "", 401},
		{"GET", local + "/admin/", "admin", "wrong", "", 401},
		{"GET", local + "/admin/status", "wrong", "fixture", "", 401},
		{"POST", local + "/admin/sources", "", "", "", 401},
		{"GET", local + "/admin/status", "admin", "fixture", "", 200},
		{"GET", private + "/admin/status", "admin", "fixture", private, 200},
		{"GET", private + "/admin/status", "admin", "fixture", "https://other.example.test", 403},
		{"POST", local + "/admin/sources", "admin", "fixture", private, 403},
		{"GET", local + "/health/live", "", "", "", 200},
		{"GET", local + "/health/ready", "", "", "", 200},
		{"POST", local + "/health/ready", "", "", "", 401},
		{"GET", local + "/health/ready/", "", "", "", 401},
	} {
		req := httptest.NewRequest(tc.method, tc.url, nil)
		if tc.user != "" {
			req.SetBasicAuth(tc.user, tc.password)
		}
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want || (w.Header().Get("WWW-Authenticate") != "") != (tc.want == 401) {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.url, w.Code, tc.want)
		}
	}
}
