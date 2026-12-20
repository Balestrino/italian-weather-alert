package frontend

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	defaultCacheInterval      = 15 * time.Second
	defaultPageReadsPerMinute = 40
	// Remembered next cursors; older ones ask the visitor to restart.
	maxRetainedCursors = 256
	// A later page is a snapshot of a saved view; do not serve it beyond the
	// default lifetime of that view.
	cursorLifetime   = 30 * time.Minute
	healthKey        = "health"
	healthDeadline   = 4 * time.Second
	coverageDeadline = 12 * time.Second
	pageDeadline     = healthDeadline + coverageDeadline + time.Second
)

// Options bound how often the frontend reads the public backend, so that the
// number of backend reads does not grow with the number of visitors.
type Options struct {
	// CacheInterval is how long one availability or first-page read is reused.
	CacheInterval time.Duration
	// PageReadsPerMinute limits backend reads for later coverage pages.
	PageReadsPerMinute int
	now                func() time.Time
}

// OptionsFromEnv reads the optional frontend settings.
func OptionsFromEnv(getenv func(string) string) (Options, error) {
	options := Options{CacheInterval: defaultCacheInterval, PageReadsPerMinute: defaultPageReadsPerMinute}
	if raw := getenv("IWA_FRONTEND_CACHE_SECONDS"); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 1 || seconds > 300 {
			return Options{}, errors.New("IWA_FRONTEND_CACHE_SECONDS must be between 1 and 300")
		}
		options.CacheInterval = time.Duration(seconds) * time.Second
	}
	if raw := getenv("IWA_FRONTEND_PAGE_READS_PER_MINUTE"); raw != "" {
		rate, err := strconv.Atoi(raw)
		if err != nil || rate < 1 || rate > 600 {
			return Options{}, errors.New("IWA_FRONTEND_PAGE_READS_PER_MINUTE must be between 1 and 600")
		}
		options.PageReadsPerMinute = rate
	}
	return options, nil
}

// outcome is one backend read, successful or not, and when it was made.
type outcome struct {
	at       time.Time
	code     int
	err      error
	health   string
	coverage coverageResponse
}

type slot struct {
	done    chan struct{}
	outcome outcome
	// until is zero for a successful later page, kept while its cursor is.
	until time.Time
}

type pageState int

const (
	pageRead pageState = iota
	pageUnknown
	pageLimited
)

// reads shares backend reads between visitors. It lives in one process.
type reads struct {
	mu        sync.Mutex
	now       func() time.Time
	interval  time.Duration
	pageRate  int
	slots     map[string]*slot
	issued    map[string]time.Time
	order     []string
	pageReads []time.Time
}

func newReads(options Options) *reads {
	if options.CacheInterval <= 0 {
		options.CacheInterval = defaultCacheInterval
	}
	if options.PageReadsPerMinute < 1 {
		options.PageReadsPerMinute = defaultPageReadsPerMinute
	}
	if options.now == nil {
		options.now = time.Now
	}
	return &reads{now: options.now, interval: options.CacheInterval, pageRate: options.PageReadsPerMinute,
		slots: map[string]*slot{}, issued: map[string]time.Time{}}
}

// shared returns the current read for key, starting one when none is usable.
// Concurrent visitors wait for the same read. The read has its own deadline,
// so one visitor leaving does not fail it for the others.
func (c *reads) shared(ctx context.Context, key string, fetch func(context.Context) outcome) outcome {
	c.mu.Lock()
	current := c.usable(key)
	if current == nil {
		current = c.start(key, fetch, true)
	}
	c.mu.Unlock()
	return wait(ctx, current)
}

// page returns a later coverage page only for a cursor this process issued.
func (c *reads) page(ctx context.Context, cursor string, fetch func(context.Context) outcome) (outcome, pageState) {
	key := "cursor:" + cursor
	c.mu.Lock()
	now := c.now()
	issuedAt, known := c.issued[cursor]
	if !known || now.Sub(issuedAt) >= cursorLifetime {
		c.mu.Unlock()
		return outcome{}, pageUnknown
	}
	current := c.usable(key)
	if current == nil {
		recent := c.pageReads[:0]
		for _, at := range c.pageReads {
			if now.Sub(at) < time.Minute {
				recent = append(recent, at)
			}
		}
		c.pageReads = recent
		if len(c.pageReads) >= c.pageRate {
			c.mu.Unlock()
			return outcome{}, pageLimited
		}
		c.pageReads = append(c.pageReads, now)
		current = c.start(key, fetch, false)
	}
	c.mu.Unlock()
	return wait(ctx, current), pageRead
}

// usable reports the slot still valid for key. The caller holds the lock.
func (c *reads) usable(key string) *slot {
	current := c.slots[key]
	if current == nil {
		return nil
	}
	select {
	case <-current.done:
		if !current.until.IsZero() && !c.now().Before(current.until) {
			return nil
		}
	default:
	}
	return current
}

// start begins a read in the background. The caller holds the lock.
func (c *reads) start(key string, fetch func(context.Context) outcome, expireSuccess bool) *slot {
	created := &slot{done: make(chan struct{})}
	c.slots[key] = created
	go func() {
		// One deadline owns the full HTTP exchange, including the body.
		timeout := coverageDeadline
		if key == healthKey {
			timeout = healthDeadline
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		result := fetch(ctx)
		c.mu.Lock()
		result.at = c.now().UTC()
		created.outcome = result
		succeeded := result.err == nil && result.code == http.StatusOK
		if expireSuccess || !succeeded {
			created.until = result.at.Add(c.interval)
		}
		if succeeded && result.coverage.Meta != nil && result.coverage.Meta.NextCursor != nil && *result.coverage.Meta.NextCursor != "" {
			c.issue(*result.coverage.Meta.NextCursor, result.at)
		}
		c.mu.Unlock()
		close(created.done)
	}()
	return created
}

// issue remembers a cursor the frontend rendered. The caller holds the lock.
func (c *reads) issue(cursor string, at time.Time) {
	if issuedAt, known := c.issued[cursor]; known {
		if at.Sub(issuedAt) >= cursorLifetime {
			c.issued[cursor] = at
			delete(c.slots, "cursor:"+cursor)
		}
		return
	}
	c.issued[cursor] = at
	c.order = append(c.order, cursor)
	for len(c.order) > maxRetainedCursors {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.issued, oldest)
		delete(c.slots, "cursor:"+oldest)
	}
}

func wait(ctx context.Context, current *slot) outcome {
	select {
	case <-current.done:
		return current.outcome
	case <-ctx.Done():
		return outcome{err: ctx.Err()}
	}
}
