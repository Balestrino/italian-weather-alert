package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Balestrino/italian-weather-alert/internal/backend/health"
)

func TestSelfProbeTargetsTheBoundListener(t *testing.T) {
	for _, tc := range []struct{ listen, endpoint, authority string }{
		{"0.0.0.0:8080", "http://127.0.0.1:8080/health/ready", ""},
		{":8080", "http://127.0.0.1:8080/health/ready", ""},
		{"[::]:8080", "http://127.0.0.1:8080/health/ready", ""},
		{"127.0.0.1:8081", "http://127.0.0.1:8081/health/ready", ""},
		{"admin-ingress:8081", "http://admin-ingress:8081/health/ready", "127.0.0.1:8081"},
	} {
		endpoint, authority, err := selfProbe(tc.listen)
		if err != nil || endpoint != tc.endpoint || authority != tc.authority {
			t.Errorf("%s: %q %q %v", tc.listen, endpoint, authority, err)
		}
	}
	if _, _, err := selfProbe("no-port"); err == nil {
		t.Error("listener without a port accepted")
	}
}

func TestSelfProbePresentsLoopbackAuthority(t *testing.T) {
	var hosts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hosts = append(hosts, r.Host)
		if !strings.HasPrefix(r.Host, "127.0.0.1:") {
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer server.Close()
	// Reach the test server by name, as a listener bound by network alias would be.
	endpoint := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)
	if err := health.HTTPAuthority(endpoint, "", "127.0.0.1:8081")(context.Background()); err != nil {
		t.Fatalf("probe with loopback authority rejected: %v (hosts %v)", err, hosts)
	}
	if err := health.HTTPAuthority(endpoint, "", "")(context.Background()); err == nil {
		t.Fatalf("probe kept the name as authority yet passed: %v", hosts)
	}
}
