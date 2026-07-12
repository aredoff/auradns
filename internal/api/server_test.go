package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/auradns/auradns/internal/db"
	"github.com/auradns/auradns/internal/rules"
	"github.com/auradns/auradns/internal/stats"
)

type mockStats struct{}

func (m *mockStats) GetSummary(_ stats.TimeWindow) (*stats.StatsSummary, error) {
	return &stats.StatsSummary{}, nil
}
func (m *mockStats) GetTopDomains(_ stats.TimeWindow, _ int, _ string) ([]stats.TopDomain, error) {
	return nil, nil
}
func (m *mockStats) GetRecentQueries(_ stats.RecentFilter) (*stats.RecentPage, error) {
	return &stats.RecentPage{Items: []stats.QueryStat{}, Total: 0, Page: 1, Limit: 50}, nil
}
func (m *mockStats) GetTimeSeries(_ stats.TimeWindow) (*stats.TimeSeriesStats, error) {
	return &stats.TimeSeriesStats{Interval: "day", Points: []stats.TimeSeriesPoint{}}, nil
}
func (m *mockStats) Close() error { return nil }

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestLoginSuccess(t *testing.T) {
	srv := newTestServer(t)
	cookie := login(t, srv, "10.0.0.1", "admin", "testpass")
	if cookie == nil {
		t.Fatal("expected session cookie")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLoginWrongPassword(t *testing.T) {
	srv := newTestServer(t)
	rec := postLogin(t, srv, "10.0.0.2", "admin", "wrong")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["attempts_left"] != float64(2) {
		t.Fatalf("expected 2 attempts left, got %v", body["attempts_left"])
	}
}

func TestLoginLockout(t *testing.T) {
	srv := newTestServer(t)
	ip := "10.0.0.3"

	for i := 0; i < 3; i++ {
		rec := postLogin(t, srv, ip, "admin", "wrong")
		if i < 2 && rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i+1, rec.Code)
		}
		if i == 2 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("attempt 3: expected 429, got %d: %s", rec.Code, rec.Body.String())
		}
	}

	rec := postLogin(t, srv, ip, "admin", "testpass")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after lockout, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRulesCRUD(t *testing.T) {
	srv := newTestServer(t)
	cookie := login(t, srv, "10.0.0.4", "admin", "testpass")

	createBody := `{"action":"deny","patterns":["*.tiktok.com"]}`
	req := httptest.NewRequest(http.MethodPost, "/api/rules", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", rec.Code)
	}

	var page struct {
		Items []db.Rule `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(page.Items))
	}
}

func TestPatchRulePosition(t *testing.T) {
	srv := newTestServer(t)
	cookie := login(t, srv, "10.0.0.5", "admin", "testpass")

	create := func(body string) int64 {
		req := httptest.NewRequest(http.MethodPost, "/api/rules", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create failed: %s", rec.Body.String())
		}
		var rule db.Rule
		if err := json.Unmarshal(rec.Body.Bytes(), &rule); err != nil {
			t.Fatal(err)
		}
		return rule.ID
	}

	first := create(`{"action":"allow","patterns":["a.com"]}`)
	second := create(`{"action":"deny","patterns":["b.com"]}`)

	patchBody := `{"position":0}`
	req := httptest.NewRequest(http.MethodPatch, "/api/rules/"+strconv.FormatInt(second, 10), bytes.NewBufferString(patchBody))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	var page struct {
		Items []db.Rule `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Items[0].ID != second || page.Items[1].ID != first {
		t.Fatalf("unexpected order: %+v", page.Items)
	}
}

func TestUnauthorized(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/rules", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func login(t *testing.T, srv *Server, ip, user, pass string) *http.Cookie {
	t.Helper()
	rec := postLogin(t, srv, ip, user, pass)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "auradns_session" {
			return c
		}
	}
	return nil
}

func postLogin(t *testing.T, srv *Server, ip, user, pass string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"username": user, "password": pass})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":12345"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("PANEL_USER", "admin")
	t.Setenv("PANEL_PASSWORD", "testpass")
	t.Setenv("SESSION_SECRET", "test-secret")

	dir := t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	gen := rules.NewGenerator(filepath.Join(dir, "rules"))
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	return NewServer(store, &mockStats{}, gen, logger)
}
