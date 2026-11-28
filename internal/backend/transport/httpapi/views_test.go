package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Balestrino/italian-weather-alert/internal/backend/publicquery"
	"github.com/Balestrino/italian-weather-alert/internal/backend/publicview"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type memoryViewStore struct {
	mu                sync.Mutex
	views             map[string]publicview.View
	next              int
	maximum           int
	createErr, getErr error
}

func (s *memoryViewStore) Create(_ context.Context, request publicview.Create) (publicview.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.createErr != nil {
		return publicview.View{}, s.createErr
	}
	s.next++
	view := publicview.View{ID: fmt.Sprintf("view-%d", s.next), Operation: request.Operation, RequestHash: request.RequestHash, Request: append(json.RawMessage(nil), request.Request...), Data: append(json.RawMessage(nil), request.Data...), History: append(json.RawMessage(nil), request.History...), EvaluationTime: request.EvaluationTime, KnownAt: request.KnownAt, CreatedAt: request.CreatedAt, ExpiresAt: request.ExpiresAt}
	if s.views == nil {
		s.views = map[string]publicview.View{}
	}
	s.views[view.ID] = view
	// Mirrors the persistent store: beyond the bound the oldest view goes.
	if s.maximum > 0 && len(s.views) > s.maximum {
		delete(s.views, fmt.Sprintf("view-%d", s.next-s.maximum))
	}
	return view, nil
}

func (s *memoryViewStore) Get(_ context.Context, id string) (publicview.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return publicview.View{}, s.getErr
	}
	view, ok := s.views[id]
	if !ok {
		return publicview.View{}, publicview.ErrNotFound
	}
	return view, nil
}

type mutableCoverageQueries struct {
	*publicQueriesFake
	mu        sync.Mutex
	prefix    string
	calls     int
	checkedAt time.Time
}

func (q *mutableCoverageQueries) Coverage(_ context.Context, request publicquery.CoverageQuery) (publicquery.CoverageResult, error) {
	if request.MunicipalityISTAT != "050004" || !fixedQueryTime(request.QueryTime) {
		return publicquery.CoverageResult{}, publicquery.ErrInvalidParameters
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.calls++
	quality := fixtureQuality()
	checkedAt := q.checkedAt
	quality.Updating.LastAttemptAt = &checkedAt
	quality.Updating.LastCompleteAt = &checkedAt
	quality.Updating.DelayThresholdSeconds = 60
	values := make([]publicquery.Coverage, 3)
	for index := range values {
		values[index] = publicquery.Coverage{SourceID: fmt.Sprintf("%s-%d", q.prefix, index), Product: "municipal", Territory: "050004", DeclaredSections: []string{"https://example.test/source"}, PublicState: "enabled", CoverageStatus: "accepted_declared_scope", CoverageLimitations: []string{}, Quality: quality}
	}
	return publicquery.CoverageResult{Sources: values, History: fixtureHistory()}, nil
}

func (q *mutableCoverageQueries) setPrefix(value string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.prefix = value
}

func (q *mutableCoverageQueries) callCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.calls
}

type coverageEnvelope struct {
	Data  []publicquery.Coverage `json:"data"`
	Meta  *publicMeta            `json:"meta"`
	Error *publicError           `json:"error"`
}

func TestPersistentViewPaginationAndFreshness(t *testing.T) {
	clock := time.Date(2026, 9, 17, 12, 0, 30, 0, time.UTC)
	queries := &mutableCoverageQueries{publicQueriesFake: &publicQueriesFake{}, prefix: "old", checkedAt: time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)}
	views := &memoryViewStore{}
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 120, Window: time.Minute, MaxPageSize: 10}, Views: views, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32))}
	testServer := httptest.NewServer(handlerWithRuntime(nil, func() time.Time { return clock }, runtime, queries))
	defer testServer.Close()
	baseQuery := "municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A00Z&known_at=2026-09-17T11%3A30%3A00Z"

	first := getCoverage(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+baseQuery)
	if len(first.Data) != 1 || first.Data[0].SourceID != "old-0" || first.Data[0].Quality.Updating.State != "ok" || first.Meta == nil || first.Meta.NextCursor == nil || first.Meta.DatasetVersion != "view-1" || first.Meta.ViewExpiresAt.Sub(clock) != 30*time.Minute {
		t.Fatalf("unexpected first page: %#v", first)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "iwa-view-test", Version: "1.0.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: testServer.URL + "/mcp", HTTPClient: testServer.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tool, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: map[string]any{"municipality_istat": "050004", "page_size": 1, "evaluation_time": "2026-09-17T12:00:00Z", "known_at": "2026-09-17T11:30:00Z", "dataset_version": first.Meta.DatasetVersion}})
	if err != nil || tool.IsError {
		t.Fatalf("MCP fixed-view request: %#v %v", tool, err)
	}
	var firstValue any
	encodedFirst, _ := json.Marshal(publicResponse{Data: first.Data, Meta: first.Meta})
	if json.Unmarshal(encodedFirst, &firstValue) != nil || !reflect.DeepEqual(firstValue, jsonValue(t, tool.StructuredContent)) {
		t.Fatalf("API/MCP fixed-view mismatch: API=%s MCP=%#v", encodedFirst, tool.StructuredContent)
	}

	queries.setPrefix("new")
	clock = time.Date(2026, 9, 17, 12, 1, 1, 0, time.UTC)
	secondURL := testServer.URL + "/v1/sources/coverage?" + baseQuery + "&cursor=" + url.QueryEscape(*first.Meta.NextCursor)
	second := getCoverage(t, testServer.Client(), secondURL)
	if len(second.Data) != 1 || second.Data[0].SourceID != "old-1" || second.Data[0].Quality.Updating.State != "delayed" || second.Meta.DatasetVersion != first.Meta.DatasetVersion || second.Meta.EvaluationTime != first.Meta.EvaluationTime || queries.callCount() != 1 {
		t.Fatalf("second page mixed data or freshness: %#v calls=%d", second, queries.callCount())
	}
	if second.Data[0].Quality.Updating.LastCompleteAt == nil || !second.Data[0].Quality.Updating.LastCompleteAt.Equal(queries.checkedAt) || second.Meta.ServedAt != clock {
		t.Fatalf("cached freshness timestamps are untruthful: %#v", second)
	}

	tampered := *first.Meta.NextCursor
	if strings.HasSuffix(tampered, "A") {
		tampered = strings.TrimSuffix(tampered, "A") + "B"
	} else {
		tampered += "A"
	}
	assertPublicError(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+baseQuery+"&cursor="+url.QueryEscape(tampered), http.StatusBadRequest, "cursor_mismatch")
	assertPublicError(t, testServer.Client(), secondURL+"&source_id=changed", http.StatusBadRequest, "cursor_mismatch")

	clock = time.Date(2026, 9, 17, 12, 31, 0, 0, time.UTC)
	assertPublicError(t, testServer.Client(), secondURL, http.StatusGone, "cursor_expired")
	fresh := getCoverage(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+baseQuery)
	if fresh.Meta.DatasetVersion == first.Meta.DatasetVersion || fresh.Data[0].SourceID != "new-0" || queries.callCount() != 2 {
		t.Fatalf("restart after expiry did not create a fresh view: %#v", fresh)
	}
}

func TestViewStorageFailuresAreUnavailable(t *testing.T) {
	clock := time.Date(2026, 9, 17, 12, 0, 30, 0, time.UTC)
	queries := &mutableCoverageQueries{publicQueriesFake: &publicQueriesFake{}, prefix: "old", checkedAt: clock}
	views := &memoryViewStore{createErr: errors.New("storage down")}
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 20, Window: time.Minute, MaxPageSize: 10}, Views: views, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32))}
	handler := handlerWithRuntime(nil, func() time.Time { return clock }, runtime, queries)
	testServer := httptest.NewServer(handler)
	defer testServer.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "iwa-unavailability-review", Version: "1.0.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: testServer.URL + "/mcp", HTTPClient: testServer.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	checkMCPUnavailable := func(arguments map[string]any) {
		t.Helper()
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: arguments})
		if err != nil || !result.IsError {
			t.Fatalf("MCP storage failure reported as data: %#v %v", result, err)
		}
		value := jsonValue(t, result.StructuredContent).(map[string]any)
		failure, ok := value["error"].(map[string]any)
		if !ok || failure["code"] != "service_unavailable" || value["data"] != nil {
			t.Fatalf("MCP storage failure became an all-clear: %#v", value)
		}
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/sources/coverage?municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A00Z&known_at=2026-09-17T11%3A30%3A00Z", nil)
	request.RemoteAddr = "192.0.2.1:1000"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "service_unavailable") {
		t.Fatalf("create failure became data: %d %s", response.Code, response.Body.String())
	}
	checkMCPUnavailable(map[string]any{"municipality_istat": "050004", "page_size": 1, "evaluation_time": "2026-09-17T12:00:00Z", "known_at": "2026-09-17T11:30:00Z"})

	views.createErr = nil
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("view recovery failed: %d %s", response.Code, response.Body.String())
	}
	var created coverageEnvelope
	if json.Unmarshal(response.Body.Bytes(), &created) != nil {
		t.Fatal("invalid recovery response")
	}
	views.getErr = errors.New("storage down")
	request = httptest.NewRequest(http.MethodGet, "/v1/sources/coverage?dataset_version="+url.QueryEscape(created.Meta.DatasetVersion), nil)
	request.RemoteAddr = "192.0.2.2:1000"
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "service_unavailable") {
		t.Fatalf("load failure became empty data: %d %s", response.Code, response.Body.String())
	}
	checkMCPUnavailable(map[string]any{"dataset_version": created.Meta.DatasetVersion})
}

func TestCompoundAndDocumentPaginationPositions(t *testing.T) {
	situation := publicquery.Situation{
		LocalMeasures:     []publicquery.Measure{{ID: "m1"}, {ID: "m2"}},
		OperationalPhases: []publicquery.OperationalPhase{{ID: "p1"}, {ID: "p2"}},
		RegionalProducts:  []publicquery.RegionalWarning{{ID: "r1"}},
		Coverage:          []publicquery.Coverage{{SourceID: "s1"}, {SourceID: "s2"}},
	}
	firstAny, positions, more, err := paginateData(situation, map[string]int{}, 1)
	first := firstAny.(publicquery.Situation)
	if err != nil || !more || first.LocalMeasures[0].ID != "m1" || first.OperationalPhases[0].ID != "p1" || first.RegionalProducts[0].ID != "r1" || first.Coverage[0].SourceID != "s1" {
		t.Fatalf("first compound page: %#v %#v %v", first, positions, err)
	}
	secondAny, _, more, err := paginateData(situation, positions, 1)
	second := secondAny.(publicquery.Situation)
	if err != nil || more || second.LocalMeasures[0].ID != "m2" || second.OperationalPhases[0].ID != "p2" || len(second.RegionalProducts) != 0 || second.Coverage[0].SourceID != "s2" {
		t.Fatalf("second compound page: %#v more=%v err=%v", second, more, err)
	}

	documents := documentData{Document: publicquery.Document{ID: "stable"}, Versions: []publicquery.Document{{VersionID: "v1"}, {VersionID: "v2"}}}
	firstDocumentAny, documentPositions, more, err := paginateData(documents, map[string]int{}, 1)
	firstDocument := firstDocumentAny.(documentData)
	if err != nil || !more || firstDocument.Document.ID != "stable" || firstDocument.Versions[0].VersionID != "v1" {
		t.Fatalf("first document page: %#v", firstDocument)
	}
	secondDocumentAny, _, more, err := paginateData(documents, documentPositions, 1)
	secondDocument := secondDocumentAny.(documentData)
	if err != nil || more || secondDocument.Document.ID != "stable" || secondDocument.Versions[0].VersionID != "v2" {
		t.Fatalf("second document page: %#v", secondDocument)
	}
}

func getCoverage(t *testing.T, client *http.Client, endpoint string) coverageEnvelope {
	t.Helper()
	response, err := client.Get(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result coverageEnvelope
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status=%d result=%#v", endpoint, response.StatusCode, result)
	}
	return result
}

func assertPublicError(t *testing.T, client *http.Client, endpoint string, status int, code string) {
	t.Helper()
	response, err := client.Get(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result coverageEnvelope
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status || result.Error == nil || result.Error.Code != code {
		t.Fatalf("GET %s: status=%d error=%#v", endpoint, response.StatusCode, result.Error)
	}
}

func TestPublicationRevocationExpiresAPIAndMCPViews(t *testing.T) {
	clock := time.Date(2026, 9, 17, 12, 0, 30, 0, time.UTC)
	scope := "development:enabled"
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 120, Window: time.Minute, MaxPageSize: 10}, Views: &memoryViewStore{}, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32)), PublicationScope: func(context.Context) (string, error) { return scope, nil }}
	server := httptest.NewServer(handlerWithRuntime(nil, func() time.Time { return clock }, runtime, &publicQueriesFake{coverageCount: 2}))
	defer server.Close()
	first := getCoverage(t, server.Client(), server.URL+"/v1/sources/coverage?municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A00Z&known_at=2026-09-17T11%3A30%3A00Z")
	if first.Meta.NextCursor == nil {
		t.Fatal("missing cursor")
	}
	scope = "development:revoked"
	assertPublicError(t, server.Client(), server.URL+"/v1/sources/coverage?cursor="+url.QueryEscape(*first.Meta.NextCursor), http.StatusGone, "cursor_expired")
	client := mcp.NewClient(&mcp.Implementation{Name: "publication-test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: server.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: map[string]any{"dataset_version": first.Meta.DatasetVersion}})
	if err != nil || !result.IsError || !strings.Contains(fmt.Sprint(result.StructuredContent), "cursor_expired") {
		t.Fatal("revoked MCP view served", result, err)
	}
	scope = "strict"
	assertPublicError(t, server.Client(), server.URL+"/v1/sources/coverage?dataset_version="+first.Meta.DatasetVersion, http.StatusGone, "cursor_expired")
}

func TestFixedViewsAcceptEquivalentInstantSpellings(t *testing.T) {
	clock := time.Date(2026, 9, 17, 12, 0, 30, 0, time.UTC)
	queries := &mutableCoverageQueries{publicQueriesFake: &publicQueriesFake{}, prefix: "old", checkedAt: time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)}
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 120, Window: time.Minute, MaxPageSize: 10}, Views: &memoryViewStore{}, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32))}
	testServer := httptest.NewServer(handlerWithRuntime(nil, func() time.Time { return clock }, runtime, queries))
	defer testServer.Close()
	// Fractional zeros are dropped when the view is stored; a client keeps its own spelling.
	baseQuery := "municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A00.000000Z&known_at=2026-09-17T13%3A30%3A00%2B02%3A00"
	first := getCoverage(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+baseQuery)
	if first.Meta == nil || first.Meta.NextCursor == nil {
		t.Fatalf("unexpected first page: %#v", first)
	}
	second := getCoverage(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+baseQuery+"&cursor="+url.QueryEscape(*first.Meta.NextCursor))
	if len(second.Data) != 1 || second.Data[0].SourceID != "old-1" || second.Meta.DatasetVersion != first.Meta.DatasetVersion {
		t.Fatalf("HTTP continuation rejected an equivalent instant spelling: %#v", second)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "iwa-instant-test", Version: "1.0.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: testServer.URL + "/mcp", HTTPClient: testServer.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, instants := range [][2]string{
		{"2026-09-17T12:00:00.000000Z", "2026-09-17T11:30:00.000Z"},
		{"2026-09-17T12:00:00Z", "2026-09-17T11:30:00Z"},
		{"2026-09-17T14:00:00+02:00", "2026-09-17T11:30:00+00:00"},
	} {
		tool, callErr := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: map[string]any{"municipality_istat": "050004", "page_size": 1, "evaluation_time": instants[0], "known_at": instants[1], "dataset_version": first.Meta.DatasetVersion}})
		if callErr != nil || tool.IsError {
			t.Fatalf("MCP fixed view rejected %v: %#v %v", instants, tool, callErr)
		}
	}
	for _, different := range []string{"2026-09-17T12:00:00.000001Z", "2026-09-17T12:00:00+01:00"} {
		tool, callErr := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: map[string]any{"municipality_istat": "050004", "page_size": 1, "evaluation_time": different, "known_at": "2026-09-17T11:30:00Z", "dataset_version": first.Meta.DatasetVersion}})
		if callErr != nil || !tool.IsError {
			t.Fatalf("MCP fixed view accepted a different instant %s: %#v %v", different, tool, callErr)
		}
	}
	assertPublicError(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A01Z&known_at=2026-09-17T11%3A30%3A00Z&cursor="+url.QueryEscape(*first.Meta.NextCursor), http.StatusBadRequest, "cursor_mismatch")
}

// anyTimeCoverage answers a past evaluation time with a source checked shortly
// before it, as publicquery computes updating at that time.
type anyTimeCoverage struct {
	*publicQueriesFake
}

func (q anyTimeCoverage) Coverage(_ context.Context, request publicquery.CoverageQuery) (publicquery.CoverageResult, error) {
	quality := fixtureQuality()
	checkedAt := request.EvaluationTime.Add(-5 * time.Minute)
	if request.EvaluationTime.After(time.Date(2026, 10, 23, 13, 0, 0, 0, time.UTC)) {
		// For a future evaluation the latest real check is an hour before delivery.
		checkedAt = time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC)
	}
	quality.Updating.LastAttemptAt, quality.Updating.LastCompleteAt, quality.Updating.DelayThresholdSeconds = &checkedAt, &checkedAt, 1800
	return publicquery.CoverageResult{Sources: []publicquery.Coverage{{SourceID: "cfr-monitoring", Product: "monitoring", Territory: "Toscana", DeclaredSections: []string{"https://example.test/source"}, PublicState: "enabled", CoverageStatus: "accepted_declared_scope", CoverageLimitations: []string{}, Quality: quality}}, History: fixtureHistory()}, nil
}

func TestHistoricalViewsKeepFreshnessAtEvaluationTime(t *testing.T) {
	clock := time.Date(2026, 10, 23, 13, 0, 0, 0, time.UTC)
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 120, Window: time.Minute, MaxPageSize: 10}, Views: &memoryViewStore{}, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32))}
	testServer := httptest.NewServer(handlerWithRuntime(nil, func() time.Time { return clock }, runtime, anyTimeCoverage{&publicQueriesFake{}}))
	defer testServer.Close()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "iwa-freshness-test", Version: "1.0.0"}, nil).Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: testServer.URL + "/mcp", HTTPClient: testServer.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, tc := range []struct {
		name, evaluation, want string
	}{
		{"historical days earlier", "2026-10-20T19:00:00Z", "ok"},
		{"future evaluation still refreshed", "2026-10-23T14:00:00Z", "delayed"},
	} {
		query := "municipality_istat=050004&evaluation_time=" + url.QueryEscape(tc.evaluation) + "&known_at=" + url.QueryEscape(tc.evaluation)
		if tc.want == "delayed" {
			query = "municipality_istat=050004&evaluation_time=" + url.QueryEscape(tc.evaluation)
		}
		api := getCoverage(t, testServer.Client(), testServer.URL+"/v1/sources/coverage?"+query)
		if len(api.Data) != 1 || api.Data[0].Quality.Updating.State != tc.want {
			t.Fatalf("%s: updating %#v", tc.name, api)
		}
		arguments := map[string]any{"municipality_istat": "050004", "evaluation_time": tc.evaluation, "dataset_version": api.Meta.DatasetVersion}
		if tc.want == "ok" {
			arguments["known_at"] = tc.evaluation
		}
		tool, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: arguments})
		if err != nil || tool.IsError {
			t.Fatalf("%s: MCP %#v %v", tc.name, tool, err)
		}
		encoded, _ := json.Marshal(publicResponse{Data: api.Data, Meta: api.Meta})
		var apiValue any
		if json.Unmarshal(encoded, &apiValue) != nil || !reflect.DeepEqual(apiValue, jsonValue(t, tool.StructuredContent)) {
			t.Fatalf("%s: API/MCP differ: API=%s MCP=%#v", tc.name, encoded, tool.StructuredContent)
		}
	}
}

func TestEvictedViewExpiresForAPIAndMCP(t *testing.T) {
	clock := time.Date(2026, 9, 17, 12, 0, 30, 0, time.UTC)
	runtime := PublicRuntime{Limits: PublicLimits{Allowance: 120, Window: time.Minute, MaxPageSize: 10}, Views: &memoryViewStore{maximum: 1}, ViewLifetime: 30 * time.Minute, CursorKey: []byte(strings.Repeat("k", 32))}
	server := httptest.NewServer(handlerWithRuntime(nil, func() time.Time { return clock }, runtime, &publicQueriesFake{coverageCount: 2}))
	defer server.Close()
	initial := server.URL + "/v1/sources/coverage?municipality_istat=050004&page_size=1&evaluation_time=2026-09-17T12%3A00%3A00Z&known_at=2026-09-17T11%3A30%3A00Z"
	first := getCoverage(t, server.Client(), initial)
	if first.Meta.NextCursor == nil {
		t.Fatal("missing cursor")
	}
	// The query that reaches the bound is served with its own view.
	second := getCoverage(t, server.Client(), initial)
	if second.Meta.NextCursor == nil || second.Meta.DatasetVersion == first.Meta.DatasetVersion {
		t.Fatalf("query at the bound was not served a new view: %#v", second.Meta)
	}
	assertPublicError(t, server.Client(), server.URL+"/v1/sources/coverage?cursor="+url.QueryEscape(*first.Meta.NextCursor), http.StatusGone, "cursor_expired")
	assertPublicError(t, server.Client(), server.URL+"/v1/sources/coverage?dataset_version="+first.Meta.DatasetVersion, http.StatusGone, "cursor_expired")
	client := mcp.NewClient(&mcp.Implementation{Name: "eviction-test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: server.Client(), DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, arguments := range []map[string]any{{"dataset_version": first.Meta.DatasetVersion}, {"cursor": *first.Meta.NextCursor}} {
		result, callErr := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_source_coverage", Arguments: arguments})
		if callErr != nil || !result.IsError || !strings.Contains(fmt.Sprint(result.StructuredContent), "cursor_expired") {
			t.Fatal("evicted MCP view served", result, callErr)
		}
	}
	// The surviving view keeps paginating.
	if page := getCoverage(t, server.Client(), server.URL+"/v1/sources/coverage?cursor="+url.QueryEscape(*second.Meta.NextCursor)); page.Meta.DatasetVersion != second.Meta.DatasetVersion {
		t.Fatalf("surviving view changed: %#v", page.Meta)
	}
}
