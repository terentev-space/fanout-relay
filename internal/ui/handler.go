package ui

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"fanout-relay/internal/buildinfo"
	"fanout-relay/internal/config"
	"fanout-relay/internal/forwarder"
)

const (
	sessionCookieName  = "fanout_relay_ui"
	sessionTokenText   = "fanout-relay-ui-session"
	maxTestResponseLen = 32 * 1024
)

type Handler struct {
	cfg    config.UIConfig
	routes []config.RouteConfig
	relay  *forwarder.Relay
	hub    *Hub
	prefix string
	token  string
}

type routeView struct {
	Name        string          `json:"name"`
	Enabled     bool            `json:"enabled"`
	Path        string          `json:"path"`
	Methods     []string        `json:"methods"`
	Defaults    defaultsView    `json:"defaults"`
	Response    responseView    `json:"response"`
	Validations validationsView `json:"validations"`
	Modify      modifyView      `json:"modify"`
	Targets     []targetView    `json:"targets"`
}

type defaultsView struct {
	Args map[string]string `json:"args"`
}

type responseView struct {
	Mode          string `json:"mode"`
	SuccessStatus int    `json:"success_status"`
	FailStatus    int    `json:"fail_status"`
}

type validationsView struct {
	Args    map[string]validationRuleView `json:"args"`
	IPs     ipValidationView              `json:"ips"`
	Headers []namedValidationRuleView     `json:"headers"`
	Queries []namedValidationRuleView     `json:"queries"`
}

type modifyView struct {
	Args    []modifyRuleView `json:"args"`
	Headers []modifyRuleView `json:"headers"`
	Queries []modifyRuleView `json:"queries"`
}

type ipValidationView struct {
	Mode   string   `json:"mode"`
	Values []string `json:"values"`
}

type namedValidationRuleView struct {
	Name string `json:"name"`
	validationRuleView
}

type validationRuleView struct {
	Type      string   `json:"type"`
	Required  bool     `json:"required"`
	Default   string   `json:"default"`
	Allowed   []string `json:"allowed"`
	Regex     string   `json:"regex"`
	Equals    string   `json:"equals"`
	Contains  string   `json:"contains"`
	Min       *float64 `json:"min"`
	Max       *float64 `json:"max"`
	MinLength *int     `json:"min_length"`
	MaxLength *int     `json:"max_length"`
}

type modifyRuleView struct {
	Name   string `json:"name"`
	Action string `json:"action"`
	Value  string `json:"value"`
	Old    string `json:"old"`
	New    string `json:"new"`
}

type targetView struct {
	Name           string         `json:"name"`
	URL            string         `json:"url"`
	TimeoutSeconds int            `json:"timeout_seconds"`
	Logs           targetLogsView `json:"logs"`
}

type targetLogsView struct {
	Success logEndpointView `json:"success"`
	Fail    logEndpointView `json:"fail"`
}

type logEndpointView struct {
	Mode string `json:"mode"`
}

type testRequest struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	Mode    string            `json:"mode"`
	DryRun  bool              `json:"dry_run"`
}

type testResponse struct {
	StatusCode    int                      `json:"status_code"`
	Headers       http.Header              `json:"headers"`
	Body          string                   `json:"body"`
	BodyTruncated bool                     `json:"body_truncated"`
	Mode          string                   `json:"mode"`
	DryRun        bool                     `json:"dry_run"`
	Preview       *forwarder.PreviewResult `json:"preview,omitempty"`
}

func NewHandler(cfg *config.Config, relay *forwarder.Relay, hub *Hub) *Handler {
	return &Handler{
		cfg:    cfg.UI,
		routes: cfg.Routes,
		relay:  relay,
		hub:    hub,
		prefix: cfg.UI.Path,
		token:  sessionToken(cfg.UI.AccessKey),
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	relPath := strings.TrimPrefix(req.URL.Path, h.prefix)
	switch {
	case req.Method == http.MethodGet && relPath == "":
		h.serveIndex(w, req)
	case req.Method == http.MethodGet && relPath == "app.js":
		serveAsset(w, "application/javascript; charset=utf-8", appJS)
	case req.Method == http.MethodGet && relPath == "styles.css":
		serveAsset(w, "text/css; charset=utf-8", stylesCSS)
	case req.Method == http.MethodPost && relPath == "login":
		h.handleLogin(w, req)
	case req.Method == http.MethodPost && relPath == "logout":
		h.handleLogout(w, req)
	case relPath == "api/routes":
		h.requireAuth(w, req, h.handleRoutes)
	case relPath == "api/events":
		h.requireAuth(w, req, h.hub.ServeSSE)
	case relPath == "api/test":
		h.requireAuth(w, req, h.handleTest)
	default:
		http.NotFound(w, req)
	}
}

func (h *Handler) serveIndex(w http.ResponseWriter, req *http.Request) {
	if !h.authorized(req) {
		serveAsset(w, "text/html; charset=utf-8", renderBuildInfo(loginHTML))
		return
	}
	serveAsset(w, "text/html; charset=utf-8", renderBuildInfo(indexHTML))
}

func (h *Handler) handleLogin(w http.ResponseWriter, req *http.Request) {
	if h.cfg.AccessKey == "" {
		http.Redirect(w, req, h.prefix, http.StatusSeeOther)
		return
	}
	if err := req.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	key := strings.TrimSpace(req.FormValue("access_key"))
	if subtle.ConstantTimeCompare([]byte(key), []byte(h.cfg.AccessKey)) != 1 {
		http.Error(w, "invalid access key", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    h.token,
		Path:     h.prefix,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	http.Redirect(w, req, h.prefix, http.StatusSeeOther)
}

func (h *Handler) handleLogout(w http.ResponseWriter, req *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     h.prefix,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	http.Redirect(w, req, h.prefix, http.StatusSeeOther)
}

func (h *Handler) handleRoutes(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	views := make([]routeView, 0, len(h.routes))
	for _, route := range h.routes {
		if !route.Enabled {
			continue
		}
		targets := make([]targetView, 0, len(route.Targets))
		for _, target := range route.Targets {
			targets = append(targets, targetView{
				Name:           target.Name,
				URL:            target.URL,
				TimeoutSeconds: target.TimeoutSeconds,
				Logs: targetLogsView{
					Success: logEndpointView{Mode: target.Logs.Success.Mode},
					Fail:    logEndpointView{Mode: target.Logs.Fail.Mode},
				},
			})
		}
		views = append(views, routeView{
			Name:    route.Name,
			Enabled: route.Enabled,
			Path:    route.Path,
			Methods: route.Methods,
			Defaults: defaultsView{
				Args: route.Defaults.Args,
			},
			Response: responseView{
				Mode:          route.Response.Mode,
				SuccessStatus: route.Response.SuccessStatus,
				FailStatus:    route.Response.FailStatus,
			},
			Validations: validationsView{
				Args: validationRuleMapView(route.Validations.Args),
				IPs: ipValidationView{
					Mode:   route.Validations.IPs.Mode,
					Values: route.Validations.IPs.Values,
				},
				Headers: namedValidationRulesView(route.Validations.Headers),
				Queries: namedValidationRulesView(route.Validations.Queries),
			},
			Modify: modifyView{
				Args:    modifyRulesView(route.Modify.Args),
				Headers: modifyRulesView(route.Modify.Headers),
				Queries: modifyRulesView(route.Modify.Queries),
			},
			Targets: targets,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"routes": views})
}

func validationRuleMapView(rules map[string]config.ValidationRule) map[string]validationRuleView {
	views := map[string]validationRuleView{}
	for name, rule := range rules {
		views[name] = validationRuleViewFromConfig(rule)
	}
	return views
}

func namedValidationRulesView(rules []config.NamedValidationRule) []namedValidationRuleView {
	views := make([]namedValidationRuleView, 0, len(rules))
	for _, rule := range rules {
		views = append(views, namedValidationRuleView{
			Name:               rule.Name,
			validationRuleView: validationRuleViewFromConfig(rule.ValidationRule),
		})
	}
	return views
}

func validationRuleViewFromConfig(rule config.ValidationRule) validationRuleView {
	return validationRuleView{
		Type:      rule.Type,
		Required:  rule.Required,
		Default:   rule.Default,
		Allowed:   rule.Allowed,
		Regex:     rule.Regex,
		Equals:    rule.Equals,
		Contains:  rule.Contains,
		Min:       rule.Min,
		Max:       rule.Max,
		MinLength: rule.MinLength,
		MaxLength: rule.MaxLength,
	}
}

func modifyRulesView(rules []config.ModifyRule) []modifyRuleView {
	views := make([]modifyRuleView, 0, len(rules))
	for _, rule := range rules {
		views = append(views, modifyRuleView{
			Name:   rule.Name,
			Action: rule.Action,
			Value:  rule.Value,
			Old:    rule.Old,
			New:    rule.New,
		})
	}
	return views
}

func (h *Handler) handleTest(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer req.Body.Close()
	var payload testRequest
	if err := json.NewDecoder(io.LimitReader(req.Body, 1024*1024)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	method := strings.ToUpper(strings.TrimSpace(payload.Method))
	if method == "" {
		method = http.MethodPost
	}
	if strings.TrimSpace(payload.Path) == "" || !strings.HasPrefix(payload.Path, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path_must_start_with_slash"})
		return
	}
	targetURL := payload.Path
	if strings.TrimSpace(payload.Query) != "" {
		query := strings.TrimPrefix(payload.Query, "?")
		if _, err := url.ParseQuery(query); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_query"})
			return
		}
		targetURL += "?" + query
	}

	relayReq := httptest.NewRequest(method, targetURL, strings.NewReader(payload.Body))
	relayReq.RemoteAddr = req.RemoteAddr
	relayReq = relayReq.WithContext(forwarder.WithRequestSource(relayReq.Context(), "ui_test"))
	for name, value := range payload.Headers {
		if strings.TrimSpace(name) == "" {
			continue
		}
		relayReq.Header.Set(name, value)
	}

	if payload.DryRun || strings.EqualFold(payload.Mode, "dry_run") {
		relayReq = relayReq.WithContext(forwarder.WithRequestSource(relayReq.Context(), "ui_dry_run"))
		preview := h.relay.Preview(relayReq)
		writeJSON(w, http.StatusOK, testResponse{
			StatusCode: http.StatusOK,
			Mode:       "dry_run",
			DryRun:     true,
			Preview:    &preview,
		})
		return
	}

	recorder := httptest.NewRecorder()
	h.relay.ServeHTTP(recorder, relayReq)
	result := recorder.Result()
	defer result.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(result.Body, maxTestResponseLen+1))
	truncated := len(body) > maxTestResponseLen
	if truncated {
		body = body[:maxTestResponseLen]
	}
	writeJSON(w, http.StatusOK, testResponse{
		StatusCode:    result.StatusCode,
		Headers:       result.Header,
		Body:          string(body),
		BodyTruncated: truncated,
		Mode:          "send",
	})
}

func (h *Handler) requireAuth(w http.ResponseWriter, req *http.Request, next http.HandlerFunc) {
	if !h.authorized(req) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	next(w, req)
}

func (h *Handler) authorized(req *http.Request) bool {
	if h.cfg.AccessKey == "" {
		return true
	}
	cookie, err := req.Cookie(sessionCookieName)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(h.token)) == 1
}

func sessionToken(accessKey string) string {
	if accessKey == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(accessKey))
	_, _ = mac.Write([]byte(sessionTokenText))
	return hex.EncodeToString(mac.Sum(nil))
}

func serveAsset(w http.ResponseWriter, contentType string, content string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, content)
}

func renderBuildInfo(content string) string {
	info := buildinfo.Current()
	replacer := strings.NewReplacer(
		"{{APP_VERSION}}", htmlEscape(info.Version),
		"{{APP_BUILD_YEAR}}", htmlEscape(info.BuildYear),
		"{{APP_AUTHOR}}", htmlEscape(info.Author),
		"{{APP_URL}}", htmlEscape(info.URL),
	)
	return replacer.Replace(content)
}

func htmlEscape(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(value)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
