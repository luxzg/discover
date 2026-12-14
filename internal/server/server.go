package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"discover/internal/auth"
	"discover/internal/buildinfo"
	"discover/internal/config"
	"discover/internal/model"
	"discover/internal/scheduler"
	"discover/internal/store"
)

const userSessionTTL = 90 * 24 * time.Hour

type API struct {
	cfg         config.Config
	store       *store.Store
	scheduler   *scheduler.Scheduler
	progress    progressSource
	guard       *auth.Guard
	user        *auth.UserGuard
	assets      http.Handler
	hideJobs    *hideJobs
	dedupeJobs  *dedupeJobs
	engineMu    sync.Mutex
	engineState engineCheckState
}

type progressSource interface {
	LastProgress() (string, time.Time)
	LastProgressMessages(limit int) []string
}

func New(cfg config.Config, st *store.Store, sched *scheduler.Scheduler, progress progressSource, guard *auth.Guard, user *auth.UserGuard, assets http.Handler) *API {
	st.ConfigureFreshness(cfg.FeedMaxAgeDays, cfg.FeedFreshnessDecayDays, cfg.ScoreEvidenceWindowHours)
	return &API{cfg: cfg, store: st, scheduler: sched, progress: progress, guard: guard, user: user, assets: assets, hideJobs: newHideJobs(), dedupeJobs: newDedupeJobs(func(ctx context.Context) (store.DedupeResult, error) {
		return st.HideAllUnreadTitleDuplicatesResult(ctx, cfg.DedupeTitleKeyChars)
	})}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/assets/", a.assets)
	mux.HandleFunc("/", a.serveFeedUI)
	mux.HandleFunc("/admin", a.serveAdminUI)

	mux.Handle("/api/login", a.withJSON(http.HandlerFunc(a.handleUserLogin)))
	mux.Handle("/api/logout", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleUserLogout)))))
	mux.Handle("/api/session", a.withJSON(http.HandlerFunc(a.handleUserSession)))
	mux.Handle("/api/feed", a.userOnly(a.withJSON(http.HandlerFunc(a.handleFeed))))
	mux.Handle("/api/feed/seen", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleMarkSeen)))))
	mux.Handle("/api/feed/refresh", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleFeedRefresh)))))
	mux.Handle("/api/feed/refresh/status", a.userOnly(a.withJSON(http.HandlerFunc(a.handleFeedRefreshStatus))))
	mux.Handle("/api/articles/action", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleArticleAction)))))
	mux.Handle("/api/articles/click", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleArticleClick)))))
	mux.Handle("/api/articles/dontshow", a.userOnly(a.userCSRF(a.withJSON(http.HandlerFunc(a.handleDontShow)))))
	mux.Handle("/api/articles/dontshow/status", a.userOnly(a.withJSON(http.HandlerFunc(a.handleHideStatus))))

	mux.Handle("/admin/api/login", a.withJSON(http.HandlerFunc(a.handleAdminLogin)))
	mux.Handle("/admin/api/logout", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminLogout)))))
	mux.Handle("/admin/api/session", a.guard.AdminOnly(a.withJSON(http.HandlerFunc(a.handleAdminSession))))
	mux.Handle("/admin/api/topics", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminTopics)))))
	mux.Handle("/admin/api/rules", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminRules)))))
	mux.Handle("/admin/api/ingest", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminIngest)))))
	mux.Handle("/admin/api/dedupe", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminDedupe)))))
	mux.Handle("/admin/api/dedupe/jobs", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleDedupeJobs)))))
	mux.Handle("/admin/api/status", a.guard.AdminOnly(a.withJSON(http.HandlerFunc(a.handleAdminStatus))))
	mux.Handle("/admin/api/archive", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleAdminArchive)))))
	mux.Handle("/admin/api/domains", a.guard.AdminOnly(a.withJSON(http.HandlerFunc(a.handleAdminDomains))))
	mux.Handle("/admin/api/grouping", a.guard.AdminOnly(a.withJSON(http.HandlerFunc(a.handleGroupReport))))
	mux.Handle("/admin/api/search-check", a.guard.AdminOnly(a.adminCSRF(a.withJSON(http.HandlerFunc(a.handleEngineCheck)))))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' https: http: data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		mux.ServeHTTP(w, r)
	})
}

func (a *API) serveFeedUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, WebFS, "web/index.html")
}

func (a *API) serveAdminUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/admin" {
		http.NotFound(w, r)
		return
	}
	if !a.guard.AllowRemote(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFileFS(w, r, WebFS, "web/admin.html")
}

func (a *API) handleFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	limit := a.cfg.DefaultBatchSize
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	fetch := a.store.FetchTopUnread
	if r.URL.Query().Get("view") == "grouped" {
		fetch = a.store.FetchGrouped
	}
	items, err := fetch(r.Context(), limit, a.cfg.FeedMinScore)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *API) handleMarkSeen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		IDs    []int64         `json:"ids"`
		Events map[int64]int64 `json:"events,omitempty"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	if len(req.IDs) > 100 || len(req.Events) > 100 {
		respondErr(w, http.StatusBadRequest, errors.New("too many cards"))
		return
	}
	if err := a.store.AdvanceFeed(r.Context(), req.IDs, req.Events); err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) handleFeedRefresh(w http.ResponseWriter, r *http.Request) {
	a.requestIngest(w, r, false)
}

func (a *API) requestIngest(w http.ResponseWriter, r *http.Request, admin bool) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	job, err := a.scheduler.RequestRun()
	var state any = job
	if !admin {
		state = readerRunState(job)
	}
	if err != nil {
		if errors.Is(err, scheduler.ErrIngestAlreadyRunning) || errors.Is(err, scheduler.ErrIngestCooldown) || errors.Is(err, scheduler.ErrSearchCheckRunning) || errors.Is(err, scheduler.ErrDedupeRunning) {
			respondJSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "state": state})
			return
		}
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusAccepted, map[string]any{"ok": true, "state": state})
}

func (a *API) handleFeedRefreshStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s := a.scheduler.Snapshot()
	// Readers need job state, not administrator-only upstream diagnostics.
	respondJSON(w, http.StatusOK, readerRunState(s))
}

func readerRunState(s scheduler.RunState) map[string]any {
	state := map[string]any{"run_id": s.RunID, "running": s.Running, "cooldown_until": s.CooldownUntil, "failed": s.LastError != ""}
	if !s.Running {
		state["outcome"] = s.LastResult.Outcome
	}
	return state
}

func (a *API) handleArticleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID     int64  `json:"id"`
		Action string `json:"action"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	var err error
	if req.ID <= 0 {
		respondErr(w, http.StatusBadRequest, errors.New("positive article ID required"))
		return
	}
	switch req.Action {
	case "up":
		err = a.store.MarkIDStatus(r.Context(), req.ID, model.StatusUseful, 1.0)
	case "down", "hide":
		err = a.store.MarkIDStatus(r.Context(), req.ID, model.StatusHidden, -2.5)
	default:
		respondErr(w, http.StatusBadRequest, errors.New("invalid action"))
		return
	}
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) handleArticleClick(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID int64 `json:"id"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	if req.ID <= 0 {
		respondErr(w, http.StatusBadRequest, errors.New("positive article ID required"))
		return
	}
	if err := a.store.MarkRead(r.Context(), req.ID); err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) handleDontShow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID         int64   `json:"id"`
		Pattern    string  `json:"pattern"`
		Penalty    float64 `json:"penalty"`
		RequestID  string  `json:"request_id"`
		VisibleIDs []int64 `json:"visible_ids"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	if req.Penalty == 0 {
		req.Penalty = a.cfg.HideRuleDefaultPenalty
	}
	if req.ID <= 0 || strings.TrimSpace(req.Pattern) == "" || !validScore(req.Penalty) || req.Penalty <= 0 {
		respondErr(w, http.StatusBadRequest, errors.New("positive article ID, pattern and penalty are required"))
		return
	}
	if len(req.RequestID) > 64 || len(req.Pattern) > 2048 || len(req.VisibleIDs) > 100 {
		respondErr(w, http.StatusBadRequest, errors.New("hide request exceeds limits"))
		return
	}
	// Status responses only retain IDs relevant to this visible batch, not the
	// potentially enormous list of all matching database rows.
	visible := map[int64]bool{req.ID: true}
	for _, id := range req.VisibleIDs {
		if id <= 0 {
			respondErr(w, http.StatusBadRequest, errors.New("invalid visible ID"))
			return
		}
		visible[id] = true
	}
	identity := req
	identity.RequestID = ""
	signature, _ := json.Marshal(identity)
	state, err := a.hideJobs.start(req.RequestID, string(signature), func(ctx context.Context) ([]int64, error) {
		ids, err := a.store.HideWithRule(ctx, req.ID, model.NegativeRule{Pattern: req.Pattern, Penalty: req.Penalty, Enabled: true})
		if err != nil {
			return nil, err
		}
		out := []int64{}
		for _, id := range ids {
			if visible[id] {
				out = append(out, id)
			}
		}
		return out, nil
	})
	if err != nil {
		if errors.Is(err, errHideBusy) || errors.Is(err, errHideConflict) {
			respondErr(w, http.StatusConflict, err)
			return
		}
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	respondJSON(w, http.StatusAccepted, state)
}

func (a *API) handleHideStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	state, ok := a.hideJobs.status(id)
	if !ok {
		if id == "" {
			respondJSON(w, http.StatusOK, map[string]any{"status": "idle"})
			return
		}
		respondErr(w, http.StatusNotFound, errors.New("hide status unavailable; reload to verify the result"))
		return
	}
	respondJSON(w, http.StatusOK, state)
}

func (a *API) handleAdminTopics(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		topics, err := a.store.ListTopics(r.Context())
		if err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		stats, err := a.store.TopicStats(r.Context())
		if err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"items": topics, "topic_stats": stats})
	case http.MethodPost:
		var req model.Topic
		if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
			respondErr(w, http.StatusBadRequest, err)
			return
		}
		if req.ID < 0 || strings.TrimSpace(req.Query) == "" || !validScore(req.Weight) {
			respondErr(w, http.StatusBadRequest, errors.New("invalid topic"))
			return
		}
		if err := a.store.UpsertTopic(r.Context(), req); err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodDelete:
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil {
			respondErr(w, http.StatusBadRequest, err)
			return
		}
		if err := a.store.DeleteTopic(r.Context(), id); err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) handleAdminRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rules, err := a.store.ListNegativeRules(r.Context())
		if err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"items": rules})
	case http.MethodPost:
		var req model.NegativeRule
		if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
			respondErr(w, http.StatusBadRequest, err)
			return
		}
		if req.ID < 0 || strings.TrimSpace(req.Pattern) == "" || !validScore(req.Penalty) || req.Penalty <= 0 {
			respondErr(w, http.StatusBadRequest, errors.New("invalid rule"))
			return
		}
		if err := a.store.UpsertNegativeRule(r.Context(), req); err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodDelete:
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil {
			respondErr(w, http.StatusBadRequest, err)
			return
		}
		if err := a.store.DeleteNegativeRule(r.Context(), id); err != nil {
			respondErr(w, http.StatusInternalServerError, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) handleAdminIngest(w http.ResponseWriter, r *http.Request) {
	a.requestIngest(w, r, true)
}

func (a *API) handleAdminDedupe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	job, state, err := a.dedupeJobs.start(a.scheduler)
	if err != nil {
		dedupeError(w, err)
		return
	}
	select {
	case <-r.Context().Done():
		return // Work remains service-owned.
	case <-job.done:
	}
	a.dedupeJobs.mu.Lock()
	state = copyDedupeState(job.state)
	a.dedupeJobs.mu.Unlock()
	if state.Result == nil {
		respondErr(w, http.StatusInternalServerError, errors.New(state.Error))
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"ok":                  true,
		"stats":               state.Result.Stats,
		"dedupe_hidden_total": state.Result.DedupeHiddenTotal,
	})
}

func (a *API) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.guard.AllowRemote(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var req struct {
		Secret string `json:"secret"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.guard.ValidateSecret(req.Secret, r.RemoteAddr); err != nil {
		if errors.Is(err, auth.ErrBlocked) {
			respondErr(w, http.StatusTooManyRequests, err)
			return
		}
		respondErr(w, http.StatusUnauthorized, err)
		return
	}
	token, expires, err := a.guard.NewSession(r.RemoteAddr, 24*time.Hour)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	csrfToken, ok := a.guard.SessionCSRF(token, r.RemoteAddr)
	if !ok {
		respondErr(w, http.StatusInternalServerError, errors.New("session initialization failed"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		Expires:  expires,
	})
	respondJSON(w, http.StatusOK, map[string]any{
		"ok":                        true,
		"csrf_token":                csrfToken,
		"hide_rule_default_penalty": a.cfg.HideRuleDefaultPenalty,
		"build_version":             buildinfo.Version,
	})
}

func (a *API) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if token, err := r.Cookie(auth.SessionCookieName); err == nil {
		a.guard.DeleteSession(token.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) handleAdminStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	counts, err := a.store.ArticleStatusCounts(r.Context())
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	dedupeHiddenTotal, err := a.store.DedupeHiddenTotal(r.Context())
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	msg, msgAt := "", time.Time{}
	msgs := []string{}
	if a.progress != nil {
		msg, msgAt = a.progress.LastProgress()
		msgs = a.progress.LastProgressMessages(2)
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"build": map[string]any{
			"version":    buildinfo.Version,
			"commit":     buildinfo.Commit,
			"built_at":   buildinfo.BuildTime,
			"build_info": buildinfo.String(),
		},
		"ingest": map[string]any{
			"state":           a.scheduler.Snapshot(),
			"last_message":    msg,
			"last_messages":   msgs,
			"last_message_at": msgAt,
		},
		"counts":              counts,
		"search_check":        a.engineSnapshot(),
		"dedupe_hidden_total": dedupeHiddenTotal,
	})
}

func (a *API) handleAdminSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	c, err := r.Cookie(auth.SessionCookieName)
	if err != nil || !a.guard.ValidateSession(c.Value, r.RemoteAddr) {
		respondErr(w, http.StatusUnauthorized, errors.New("sign in required"))
		return
	}
	csrfToken, ok := a.guard.SessionCSRF(c.Value, r.RemoteAddr)
	if !ok {
		respondErr(w, http.StatusUnauthorized, errors.New("sign in required"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    c.Value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	respondJSON(w, http.StatusOK, map[string]any{
		"ok":                        true,
		"csrf_token":                csrfToken,
		"hide_rule_default_penalty": a.cfg.HideRuleDefaultPenalty,
		"build_version":             buildinfo.Version,
	})
}

func (a *API) handleUserLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Username string `json:"username"`
		Secret   string `json:"secret"`
	}
	if err := decodeJSON(r, a.cfg.MaxBodyBytes, &req); err != nil {
		respondErr(w, http.StatusBadRequest, err)
		return
	}
	if err := a.user.ValidateCredentials(req.Username, req.Secret, r.RemoteAddr); err != nil {
		if errors.Is(err, auth.ErrUserBlocked) {
			respondErr(w, http.StatusTooManyRequests, err)
			return
		}
		respondErr(w, http.StatusUnauthorized, err)
		return
	}
	token, expires, err := a.user.NewSession(r.RemoteAddr, userSessionTTL)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err)
		return
	}
	csrfToken, ok := a.user.SessionCSRF(token, r.RemoteAddr)
	if !ok {
		respondErr(w, http.StatusInternalServerError, errors.New("session initialization failed"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.UserSessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		Expires:  expires,
	})
	respondJSON(w, http.StatusOK, map[string]any{
		"ok":                        true,
		"csrf_token":                csrfToken,
		"hide_rule_default_penalty": a.cfg.HideRuleDefaultPenalty,
		"build_version":             buildinfo.Version,
	})
}

func (a *API) handleUserLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if token, err := r.Cookie(auth.UserSessionCookieName); err == nil {
		a.user.DeleteSession(token.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.UserSessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) handleUserSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	c, err := r.Cookie(auth.UserSessionCookieName)
	if err != nil || !a.user.ValidSession(c.Value, r.RemoteAddr) {
		respondErr(w, http.StatusUnauthorized, errors.New("sign in required"))
		return
	}
	csrfToken, ok := a.user.SessionCSRF(c.Value, r.RemoteAddr)
	if !ok {
		respondErr(w, http.StatusUnauthorized, errors.New("sign in required"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.UserSessionCookieName,
		Value:    c.Value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.cfg.EnableTLS,
		Expires:  time.Now().Add(userSessionTTL),
	})
	respondJSON(w, http.StatusOK, map[string]any{
		"ok":                        true,
		"csrf_token":                csrfToken,
		"hide_rule_default_penalty": a.cfg.HideRuleDefaultPenalty,
		"build_version":             buildinfo.Version,
	})
}

func decodeJSON(r *http.Request, maxBody int64, out any) error {
	if maxBody <= 0 {
		maxBody = 1 << 20
	}
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return err
	}
	if int64(len(data)) > maxBody {
		return errors.New("request body too large")
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("expected one JSON value")
	}
	return nil
}

func validScore(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 10000 }

func (a *API) renewCookie(w http.ResponseWriter, name, token string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.cfg.EnableTLS, Expires: time.Now().Add(ttl)})
}

func (a *API) withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		poll := r.URL.Path == "/admin/api/status" || (r.Method == http.MethodGet && r.URL.Path == "/admin/api/dedupe/jobs")
		if !poll && strings.HasPrefix(r.URL.Path, "/admin/api/") && r.URL.Path != "/admin/api/logout" && r.URL.Path != "/admin/api/login" && a.guard.AllowRemote(r.RemoteAddr) {
			if c, err := r.Cookie(auth.SessionCookieName); err == nil && a.guard.ValidateSession(c.Value, r.RemoteAddr) {
				a.renewCookie(w, c.Name, c.Value, 24*time.Hour)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) userOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(auth.UserSessionCookieName)
		if err != nil || !a.user.ValidSession(c.Value, r.RemoteAddr) {
			respondErr(w, http.StatusUnauthorized, errors.New("sign in required"))
			return
		}
		if r.URL.Path != "/api/logout" {
			a.renewCookie(w, c.Name, c.Value, userSessionTTL)
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) userCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(auth.UserSessionCookieName)
		if err != nil || !a.user.ValidateCSRF(c.Value, r.RemoteAddr, r.Header.Get("X-CSRF-Token")) {
			respondErr(w, http.StatusForbidden, errors.New("csrf token invalid"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) adminCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(auth.SessionCookieName)
		if err != nil || !a.guard.ValidateCSRF(c.Value, r.RemoteAddr, r.Header.Get("X-CSRF-Token")) {
			respondErr(w, http.StatusForbidden, errors.New("csrf token invalid"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func respondJSON(w http.ResponseWriter, code int, payload any) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondErr(w http.ResponseWriter, code int, err error) {
	if code >= 500 {
		log.Printf("api: %v", err)
		err = errors.New("server operation failed; check service logs")
	}
	respondJSON(w, code, map[string]any{"error": err.Error()})
}
