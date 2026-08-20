package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/auradns/auradns/internal/auth"
	"github.com/auradns/auradns/internal/db"
	"github.com/auradns/auradns/internal/rules"
	"github.com/auradns/auradns/internal/stats"
	"github.com/auradns/auradns/internal/web"
	"github.com/auradns/auradns/pkg/policy"
)

type Server struct {
	store         *db.Store
	stats         stats.Repository
	generator     *rules.Generator
	logger        *slog.Logger
	authUser      string
	authPass      string
	lockout       *auth.Lockout
	session       *auth.Session
}

func NewServer(store *db.Store, statsRepo stats.Repository, generator *rules.Generator, logger *slog.Logger) *Server {
	return &Server{
		store:     store,
		stats:     statsRepo,
		generator: generator,
		logger:    logger,
		authUser:  env("PANEL_USER", "admin"),
		authPass:  env("PANEL_PASSWORD", "changeme"),
		lockout:   auth.NewLockout(store),
		session:   auth.NewSession(env("SESSION_SECRET", "change-me")),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/session", s.handleSession)
	mux.HandleFunc("GET /api/rules", s.handleListRules)
	mux.HandleFunc("POST /api/rules", s.handleCreateRule)
	mux.HandleFunc("PUT /api/rules/reorder", s.handleReorderRules)
	mux.HandleFunc("GET /api/rules/{id}", s.handleGetRule)
	mux.HandleFunc("PATCH /api/rules/{id}", s.handlePatchRule)
	mux.HandleFunc("DELETE /api/rules/{id}", s.handleDeleteRule)
	mux.HandleFunc("GET /api/evaluate", s.handleEvaluate)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PATCH /api/settings", s.handlePatchSettings)
	mux.HandleFunc("GET /api/stats", s.handleStats)
	mux.HandleFunc("GET /api/stats/summary", s.handleStatsSummary)
	mux.HandleFunc("GET /api/stats/top", s.handleStatsTop)
	mux.HandleFunc("GET /api/stats/recent", s.handleStatsRecent)

	staticFS, err := fs.Sub(web.Static, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", spaHandler(staticFS))

	handler := cors(auth.RequireSession(s.session, mux))
	return handler
}

func spaHandler(staticFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(staticFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/api") {
			if _, err := fs.Stat(staticFS, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
				r.URL.Path = "/"
			}
		}
		fileServer.ServeHTTP(w, r)
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := auth.ClientIP(r)

	status, err := s.lockout.Check(ip)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if status.Locked {
		writeLockout(w, status.LockedUntil)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Username != s.authUser || req.Password != s.authPass {
		status, err = s.lockout.RecordFailure(ip)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if status.Locked {
			writeLockout(w, status.LockedUntil)
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error":         "invalid credentials",
			"attempts_left": status.AttemptsLeft,
		})
		return
	}

	if err := s.lockout.Reset(ip); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.session.Create(w)
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (s *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	s.session.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if !s.session.Valid(r) {
		writeError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func writeLockout(w http.ResponseWriter, lockedUntil *time.Time) {
	body := map[string]any{"error": "ip locked"}
	if lockedUntil != nil {
		body["locked_until"] = lockedUntil.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusTooManyRequests, body)
}

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := parsePage(r, 20, 100)
	items, total, err := s.store.ListRulesPage(offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if items == nil {
		items = []db.Rule{}
	}
	writeJSON(w, http.StatusOK, Page[db.Rule]{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

type createRuleRequest struct {
	Name     string        `json:"name"`
	Action   db.RuleAction `json:"action"`
	Patterns []string      `json:"patterns"`
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request) {
	var req createRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	action, err := parseRuleAction(req.Action)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	patterns, err := policy.NormalizePatterns(req.Patterns)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	rule, err := s.store.CreateRule(action, patterns, strings.TrimSpace(req.Name))
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err := s.syncPolicy(); err != nil {
		s.logger.Error("sync policy failed", "error", err)
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleGetRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	rule, err := s.store.GetRule(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

type patchRuleRequest struct {
	Name     *string        `json:"name"`
	Action   *db.RuleAction `json:"action"`
	Patterns *[]string      `json:"patterns"`
	Enabled  *bool          `json:"enabled"`
	Position *int           `json:"position"`
}

func (s *Server) handlePatchRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req patchRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var action *db.RuleAction
	if req.Action != nil {
		a, err := parseRuleAction(*req.Action)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		action = &a
	}
	var patterns *[]string
	if req.Patterns != nil {
		normalized, err := policy.NormalizePatterns(*req.Patterns)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		patterns = &normalized
	}
	var name *string
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		name = &trimmed
	}
	rule, err := s.store.UpdateRule(id, action, patterns, req.Enabled, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if req.Position != nil {
		if err := s.store.MoveRuleToPosition(id, *req.Position); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, err)
				return
			}
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		rule, err = s.store.GetRule(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	if err := s.syncPolicy(); err != nil {
		s.logger.Error("sync policy failed", "error", err)
	}
	writeJSON(w, http.StatusOK, rule)
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.DeleteRule(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.syncPolicy(); err != nil {
		s.logger.Error("sync policy failed", "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

type reorderRulesRequest struct {
	IDs []int64 `json:"ids"`
}

func (s *Server) handleReorderRules(w http.ResponseWriter, r *http.Request) {
	var req reorderRulesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, errors.New("ids must not be empty"))
		return
	}
	if err := s.store.ReorderRules(req.IDs); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.syncPolicy(); err != nil {
		s.logger.Error("sync policy failed", "error", err)
	}
	items, err := s.store.ListRules()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	domain := r.URL.Query().Get("domain")
	if domain == "" {
		writeError(w, http.StatusBadRequest, errors.New("domain query param required"))
		return
	}
	p, err := s.loadPolicy()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	result := policy.Evaluate(domain, p)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	var req db.Settings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.UpdateSettings(req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.syncPolicy(); err != nil {
		s.logger.Error("sync policy failed", "error", err)
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handleStatsSummary(w http.ResponseWriter, r *http.Request) {
	window, err := parseTimeWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	summary, err := s.stats.GetSummary(window)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleStatsTop(w http.ResponseWriter, r *http.Request) {
	window, err := parseTimeWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	limit := parseLimit(r, 20)
	action := r.URL.Query().Get("action")
	items, err := s.stats.GetTopDomains(window, limit, action)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if items == nil {
		items = []stats.TopDomain{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleStatsRecent(w http.ResponseWriter, r *http.Request) {
	window, err := parseTimeWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	page, limit, offset := parsePage(r, 50, 100)
	filter := stats.RecentFilter{
		Since:    window.Since,
		Until:    window.Until,
		Limit:    limit,
		Offset:   offset,
		Action:   r.URL.Query().Get("action"),
		Domain:   strings.TrimSpace(r.URL.Query().Get("domain")),
		ClientIP: strings.TrimSpace(r.URL.Query().Get("client_ip")),
	}
	result, err := s.stats.GetRecentQueries(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	result.Page = page
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	window, err := parseTimeWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	series, err := s.stats.GetTimeSeries(window)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, series)
}

func (s *Server) SyncOnStart() error {
	return s.syncPolicy()
}

func (s *Server) syncPolicy() error {
	rulesList, err := s.store.LoadPolicy()
	if err != nil {
		return err
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return err
	}
	return s.generator.Sync(rulesList, settings)
}

func (s *Server) loadPolicy() (policy.Policy, error) {
	rulesList, err := s.store.LoadPolicy()
	if err != nil {
		return policy.Policy{}, err
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return policy.Policy{}, err
	}
	return rules.BuildPolicy(rulesList, settings), nil
}

func parseRuleAction(action db.RuleAction) (db.RuleAction, error) {
	switch action {
	case db.RuleActionAllow, db.RuleActionDeny:
		return action, nil
	default:
		return "", errors.New("action must be allow or deny")
	}
}

func parseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

func parseTimeWindow(r *http.Request) (stats.TimeWindow, error) {
	fromRaw := strings.TrimSpace(r.URL.Query().Get("from"))
	if fromRaw != "" {
		since, err := parseDateTime(fromRaw)
		if err != nil {
			return stats.TimeWindow{}, err
		}
		until := time.Now().UTC()
		if toRaw := strings.TrimSpace(r.URL.Query().Get("to")); toRaw != "" {
			until, err = parseDateTime(toRaw)
			if err != nil {
				return stats.TimeWindow{}, err
			}
		}
		if !until.After(since) {
			return stats.TimeWindow{}, errors.New("to must be after from")
		}
		return stats.TimeWindow{Since: since.UTC(), Until: until.UTC()}, nil
	}

	if hours, err := strconv.Atoi(r.URL.Query().Get("hours")); err == nil && hours > 0 {
		now := time.Now().UTC()
		return stats.TimeWindow{
			Since: now.Add(-time.Duration(hours) * time.Hour),
			Until: now,
		}, nil
	}
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days <= 0 {
		days = 7
	}
	now := time.Now().UTC()
	return stats.TimeWindow{
		Since: now.Add(-time.Duration(days) * 24 * time.Hour),
		Until: now,
	}, nil
}

func parseDateTime(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	formats := []string{
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, layout := range formats {
		if t, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("invalid datetime format")
}

func parseLimit(r *http.Request, defaultLimit int) int {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		return defaultLimit
	}
	if limit > 200 {
		return 200
	}
	return limit
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
