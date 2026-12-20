package main

import (
	"net"
	"net/http"

	"github.com/Balestrino/italian-weather-alert/internal/backend/health"
	"github.com/Balestrino/italian-weather-alert/internal/backend/transport/httpapi"
	"github.com/Balestrino/italian-weather-alert/internal/backoffice"
	"github.com/Balestrino/italian-weather-alert/internal/platform/httpserver"
)

func listenerHandler(role string, checks map[string]health.Check, queries httpapi.PublicQueries, public httpapi.PublicRuntime, admin backoffice.AdminRuntime, password string) http.Handler {
	switch role {
	case "public":
		return httpapi.HandlerWithPublicRuntime(checks, queries, public)
	case "admin":
		return backoffice.AuthenticatedHandler(checks, admin, password)
	default:
		// Preserve the health-only listener for the worker role without a subcommand.
		mux := http.NewServeMux()
		httpserver.HealthRoutes(mux, checks, false)
		return mux
	}
}

// selfProbe returns where the container health check reaches its own listener.
// A listener bound by name to a single network interface is not on loopback,
// so the probe connects to that name; it presents the loopback authority the
// administrative boundary expects from a local request.
func selfProbe(listen string) (endpoint, authority string, err error) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", "", err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	if net.ParseIP(host) == nil {
		authority = net.JoinHostPort("127.0.0.1", port)
	}
	return "http://" + net.JoinHostPort(host, port) + "/health/ready", authority, nil
}
