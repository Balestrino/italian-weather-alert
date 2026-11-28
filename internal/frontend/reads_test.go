package frontend

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// chainBackend serves a coverage chain: the first page links c1, c1 links c2…
type chainBackend struct {
	health, first, pages atomic.Int64
	failing              atomic.Bool
	server               *httptest.Server
}

func newChainBackend(t *testing.T) *chainBackend {
	t.Helper()
	b := &chainBackend{}
	b.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/ready" {
			b.health.Add(1)
			if b.failing.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			fmt.Fprint(w, `{"status":"ready"}`)
			return
		}
		next := "c1"
		if cursor := r.URL.Query().Get("cursor"); cursor != "" {
			b.pages.Add(1)
			var index int
			fmt.Sscanf(cursor, "c%d", &index)
			next = fmt.Sprintf("c%d", index+1)
		} else {
			b.first.Add(1)
		}
		if b.failing.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, `{"data":[],"meta":{"served_at":"2026-10-01T12:00:00Z","next_cursor":%q,"limitations":[]}}`, next)
	}))
	t.Cleanup(b.server.Close)
	return b
}

type fakeClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

var observed = regexp.MustCompile(`Verifica effettuata il ([^.]+)\.`)

func TestManyVisitorsShareOneAvailabilityAndCoverageRead(t *testing.T) {
	backend := newChainBackend(t)
	clock := &fakeClock{at: time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)}
	h, err := HandlerWithOptions(backend.server.URL, Options{CacheInterval: 15 * time.Second, PageReadsPerMinute: 40, now: clock.now})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	bodies := make([]string, 50)
	for i := range bodies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			bodies[i] = w.Body.String()
		}()
	}
	wg.Wait()
	if backend.health.Load() != 1 || backend.first.Load() != 1 {
		t.Fatalf("visitors multiplied reads: health=%d first=%d", backend.health.Load(), backend.first.Load())
	}
	for _, body := range bodies {
		if !strings.Contains(body, "Disponibile") || !strings.Contains(body, "28/11/2026 09:00:00 UTC") {
			t.Fatalf("visitor did not see the shared read: %s", body)
		}
	}
	// A later visitor inside the interval sees the time of the read, not of the render.
	clock.advance(10 * time.Second)
	if got := observed.FindStringSubmatch(get(t, h, "/")); got == nil || got[1] != "28/11/2026 09:00:00 UTC" {
		t.Fatalf("observation time is not the read time: %v", got)
	}
	// After the interval both are read again, once.
	clock.advance(5 * time.Second)
	if got := observed.FindStringSubmatch(get(t, h, "/")); got == nil || got[1] != "28/11/2026 09:00:15 UTC" {
		t.Fatalf("read was not refreshed after the interval: %v", got)
	}
	if backend.health.Load() != 2 || backend.first.Load() != 2 {
		t.Fatalf("unexpected refresh reads: health=%d first=%d", backend.health.Load(), backend.first.Load())
	}
}

func TestOnlyIssuedCursorsReachTheBackend(t *testing.T) {
	backend := newChainBackend(t)
	clock := &fakeClock{at: time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)}
	h, err := HandlerWithOptions(backend.server.URL, Options{CacheInterval: 15 * time.Second, PageReadsPerMinute: 40, now: clock.now})
	if err != nil {
		t.Fatal(err)
	}
	// Before any page was rendered no cursor is known, not even a valid one.
	for _, cursor := range []string{"c1", "invented", "c99"} {
		if body := get(t, h, "/?cursor="+cursor); !strings.Contains(body, "Pagina scaduta. Riparti dalla prima pagina.") {
			t.Fatalf("unknown cursor %s was not asked to restart: %s", cursor, body)
		}
	}
	if backend.pages.Load() != 0 || backend.first.Load() != 0 {
		t.Fatal("an unknown cursor caused a coverage read")
	}
	if body := get(t, h, "/"); !strings.Contains(body, `/?cursor=c1`) {
		t.Fatalf("first page did not issue its cursor: %s", body)
	}
	// An issued cursor is read once and then served from memory, also after the interval.
	for range 5 {
		if body := get(t, h, "/?cursor=c1"); !strings.Contains(body, "successiva alla prima") || !strings.Contains(body, `/?cursor=c2`) {
			t.Fatalf("issued cursor not served: %s", body)
		}
		clock.advance(20 * time.Second)
	}
	if backend.pages.Load() != 1 {
		t.Fatalf("issued cursor read %d times", backend.pages.Load())
	}
	// A cursor older than the lifetime of its view asks the visitor to restart.
	clock.advance(cursorLifetime)
	if body := get(t, h, "/?cursor=c1"); !strings.Contains(body, "Pagina scaduta") || backend.pages.Load() != 1 {
		t.Fatalf("expired cursor still served or read: %s", body)
	}
}

func TestLaterPageRateLeavesFirstPageAvailable(t *testing.T) {
	backend := newChainBackend(t)
	clock := &fakeClock{at: time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)}
	h, err := HandlerWithOptions(backend.server.URL, Options{CacheInterval: 15 * time.Second, PageReadsPerMinute: 3, now: clock.now})
	if err != nil {
		t.Fatal(err)
	}
	get(t, h, "/")
	for index := 1; index <= 3; index++ {
		if body := get(t, h, fmt.Sprintf("/?cursor=c%d", index)); !strings.Contains(body, "successiva alla prima") {
			t.Fatalf("page %d within the rate was not served: %s", index, body)
		}
	}
	if body := get(t, h, "/?cursor=c4"); !strings.Contains(body, "Accesso temporaneamente limitato") {
		t.Fatalf("page beyond the rate was not limited: %s", body)
	}
	if backend.pages.Load() != 3 {
		t.Fatalf("later-page reads exceeded the rate: %d", backend.pages.Load())
	}
	// Pages already read and the first page stay available to everyone.
	clock.advance(20 * time.Second)
	if body := get(t, h, "/"); !strings.Contains(body, "pagina corrente") || strings.Contains(body, "limitato") {
		t.Fatalf("first page was affected by the later-page rate: %s", body)
	}
	if body := get(t, h, "/?cursor=c2"); !strings.Contains(body, "successiva alla prima") {
		t.Fatalf("remembered page was limited: %s", body)
	}
	// The rate is a sliding minute.
	clock.advance(time.Minute)
	if body := get(t, h, "/?cursor=c4"); !strings.Contains(body, "successiva alla prima") {
		t.Fatalf("page still limited after the window: %s", body)
	}
}

func TestFailureIsNotShownAsSuccessAndIsRetried(t *testing.T) {
	backend := newChainBackend(t)
	clock := &fakeClock{at: time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)}
	h, err := HandlerWithOptions(backend.server.URL, Options{CacheInterval: 15 * time.Second, PageReadsPerMinute: 40, now: clock.now})
	if err != nil {
		t.Fatal(err)
	}
	if body := get(t, h, "/"); !strings.Contains(body, "Disponibile") || !strings.Contains(body, "pagina corrente") {
		t.Fatalf("healthy page missing: %s", body)
	}
	backend.failing.Store(true)
	// Inside the interval the earlier result is still the displayed read.
	clock.advance(10 * time.Second)
	if body := get(t, h, "/"); !strings.Contains(body, "09:00:00 UTC") {
		t.Fatalf("result changed inside its interval: %s", body)
	}
	// Once it ends the failure is reported, never the earlier success.
	clock.advance(5 * time.Second)
	body := get(t, h, "/")
	if !strings.Contains(body, "Non disponibile") || !strings.Contains(body, "temporaneamente non disponibili") || strings.Contains(body, "pagina corrente") {
		t.Fatalf("failure shown as success: %s", body)
	}
	// A failure is kept for one interval, then retried.
	reads := backend.first.Load()
	get(t, h, "/")
	if backend.first.Load() != reads {
		t.Fatal("failure was retried inside its interval")
	}
	backend.failing.Store(false)
	clock.advance(15 * time.Second)
	if body := get(t, h, "/"); !strings.Contains(body, "Disponibile") || !strings.Contains(body, "pagina corrente") {
		t.Fatalf("recovery not shown after the interval: %s", body)
	}
}

func TestFrontendOptions(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	options, err := OptionsFromEnv(env(nil))
	if err != nil || options.CacheInterval != 15*time.Second || options.PageReadsPerMinute != 40 {
		t.Fatalf("defaults: %+v %v", options, err)
	}
	options, err = OptionsFromEnv(env(map[string]string{"IWA_FRONTEND_CACHE_SECONDS": "60", "IWA_FRONTEND_PAGE_READS_PER_MINUTE": "10"}))
	if err != nil || options.CacheInterval != time.Minute || options.PageReadsPerMinute != 10 {
		t.Fatalf("configured: %+v %v", options, err)
	}
	for key, values := range map[string][]string{
		"IWA_FRONTEND_CACHE_SECONDS":         {"0", "301", "-1", "fast", "1.5"},
		"IWA_FRONTEND_PAGE_READS_PER_MINUTE": {"0", "601", "many"},
	} {
		for _, value := range values {
			if _, err := OptionsFromEnv(env(map[string]string{key: value})); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s=%s accepted: %v", key, value, err)
			}
		}
	}
}
