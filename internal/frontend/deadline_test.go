package frontend

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestSlowCoverageReachesStatusPage(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/ready" {
			fmt.Fprint(w, `{"status":"ready"}`)
			return
		}
		// Exceed both the former HTTP and page deadlines on a real HTTP read.
		select {
		case <-time.After(5200 * time.Millisecond):
			fmt.Fprint(w, emptyCoverage)
		case <-r.Context().Done():
		}
	}))
	defer backend.Close()
	h, err := Handler(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	body := get(t, h, "/")
	if !strings.Contains(body, "Nessuna fonte restituita") || !strings.Contains(body, "Disponibile") {
		t.Fatal("slow, valid coverage and readiness must both be displayed")
	}
}

func TestSharedReadDeadlines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := newReads(Options{})
		stalled := func(ctx context.Context) outcome {
			<-ctx.Done()
			return outcome{err: ctx.Err()}
		}
		for _, tc := range []struct {
			key  string
			want time.Duration
		}{{"health", 4 * time.Second}, {"first", 12 * time.Second}, {"cursor:c1", 12 * time.Second}} {
			start := time.Now()
			result := cache.shared(t.Context(), tc.key, stalled)
			if result.err != context.DeadlineExceeded || time.Since(start) != tc.want {
				t.Fatalf("%s: duration %v, error %v", tc.key, time.Since(start), result.err)
			}
		}
	})
}
