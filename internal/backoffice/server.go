// Package backoffice serves the private administrative HTML and JSON interface.
package backoffice

import (
	"crypto/subtle"
	"net/http"

	"github.com/Balestrino/italian-weather-alert/internal/backend/health"
	"github.com/Balestrino/italian-weather-alert/internal/platform/httpserver"
)

func Handler(checks map[string]health.Check) http.Handler {
	mux := http.NewServeMux()
	httpserver.HealthRoutes(mux, checks, true)
	adminRoutes(mux)
	return adminBoundary(mux)
}

// AuthenticatedHandler applies browser checks before issuing a challenge.
// Only the two exact, read-only container probes bypass the password.
func AuthenticatedHandler(checks map[string]health.Check, runtime AdminRuntime, password string) http.Handler {
	next := administration(checks, runtime)
	return adminBoundaryWithOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probe := (r.Method == http.MethodGet || r.Method == http.MethodHead) && (r.URL.Path == "/health/live" || r.URL.Path == "/health/ready")
		if !probe {
			user, provided, ok := r.BasicAuth()
			if !ok || len(r.Header.Values("Authorization")) != 1 || user != "admin" || password == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(password)) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="IWA administration"`)
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	}), runtime.PrivateOrigin)
}

func administration(checks map[string]health.Check, runtime AdminRuntime) http.Handler {
	mux := http.NewServeMux()
	adminSourceRoutes(mux, runtime)
	adminEmbeddingRoutes(mux, runtime)
	adminOverviewRoutes(mux, runtime)
	adminTerritoryRoutes(mux, runtime)
	adminAlertRoutes(mux, runtime)
	mux.Handle("/", adminMux(checks))
	return adminTerritorialContext(mux, runtime)
}

func adminMux(checks map[string]health.Check) http.Handler {
	mux := http.NewServeMux()
	httpserver.HealthRoutes(mux, checks, true)
	adminRoutes(mux)
	return mux
}
