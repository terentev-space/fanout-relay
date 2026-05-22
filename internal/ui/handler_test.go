package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fanout-relay/internal/config"
	"fanout-relay/internal/forwarder"
)

func TestAuthMiddleware(t *testing.T) {
	cfg := testConfig(t, "https://example.com/hook")
	cfg.UI.AccessKey = "secret"
	relay, err := forwarder.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg, relay, NewHub())

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/_ui/api/routes", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d", unauthorized.Code)
	}

	login := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/_ui/login", strings.NewReader("access_key=secret"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(login, req)
	if login.Code != http.StatusSeeOther {
		t.Fatalf("expected login redirect, got %d", login.Code)
	}
	if len(login.Result().Cookies()) == 0 {
		t.Fatal("expected session cookie")
	}

	authorized := httptest.NewRecorder()
	routesReq := httptest.NewRequest(http.MethodGet, "/_ui/api/routes", nil)
	routesReq.AddCookie(login.Result().Cookies()[0])
	handler.ServeHTTP(authorized, routesReq)
	if authorized.Code != http.StatusOK {
		t.Fatalf("expected routes response, got %d", authorized.Code)
	}
}

func TestOpenUIAllowsRoutesAPI(t *testing.T) {
	cfg := testConfig(t, "https://example.com/hook")
	relay, err := forwarder.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg, relay, NewHub())

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/_ui/api/routes", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("expected routes response, got %d", response.Code)
	}
	var payload struct {
		Routes []routeView `json:"routes"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Routes) != 1 {
		t.Fatalf("expected one route, got %d", len(payload.Routes))
	}
	route := payload.Routes[0]
	if route.Response.Mode != config.ResponseFirstSuccess {
		t.Fatalf("expected response config in routes api, got %+v", route.Response)
	}
	if _, ok := route.Validations.Args["id"]; !ok {
		t.Fatalf("expected arg validation in routes api: %+v", route.Validations.Args)
	}
	if len(route.Validations.Headers) != 1 || route.Validations.Headers[0].Name != "X-Test" {
		t.Fatalf("expected header validation in routes api: %+v", route.Validations.Headers)
	}
	if len(route.Modify.Headers) != 1 || route.Modify.Headers[0].Action != "set" {
		t.Fatalf("expected modify summary in routes api: %+v", route.Modify.Headers)
	}
}

func TestIndexRendersBuildInfo(t *testing.T) {
	cfg := testConfig(t, "https://example.com/hook")
	relay, err := forwarder.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg, relay, NewHub())

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/_ui/", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("expected index response, got %d", response.Code)
	}
	body := response.Body.String()
	for _, expected := range []string{"Fanout Relay dev", "2026", "Ivan Terentev", "https://github.com/terentev-space/fanout-relay"} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected build info %q in index body", expected)
		}
	}
	if strings.Contains(body, "{{APP_") {
		t.Fatalf("expected all build info placeholders to be rendered: %s", body)
	}
}

func TestTestRequestUsesRelay(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("accepted"))
	}))
	defer target.Close()

	cfg := testConfig(t, target.URL)
	relay, err := forwarder.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg, relay, NewHub())

	body := `{"method":"POST","path":"/hook","headers":{"Content-Type":"application/json"},"body":"{\"ok\":true}"}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/_ui/api/test", strings.NewReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("expected test api response, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), `"status_code":202`) {
		t.Fatalf("expected relayed status code, got %s", response.Body.String())
	}
}

func TestTestRequestDryRunDoesNotSendToTarget(t *testing.T) {
	called := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		called = true
		w.WriteHeader(http.StatusAccepted)
	}))
	defer target.Close()

	cfg := testConfig(t, target.URL)
	relay, err := forwarder.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg, relay, NewHub())

	body := `{"method":"POST","path":"/hook","mode":"dry_run","dry_run":true,"headers":{"Content-Type":"application/json"},"body":"{\"ok\":true}"}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/_ui/api/test", strings.NewReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("expected test api response, got %d", response.Code)
	}
	if called {
		t.Fatal("dry run must not send to target")
	}
	if !strings.Contains(response.Body.String(), `"dry_run":true`) || !strings.Contains(response.Body.String(), `"success":true`) {
		t.Fatalf("expected dry-run preview response, got %s", response.Body.String())
	}
}

func testConfig(t *testing.T, targetURL string) *config.Config {
	t.Helper()
	cfg := &config.Config{
		Server: config.ServerConfig{Listen: ":8080"},
		UI:     config.UIConfig{Enabled: true, Path: "/_ui/"},
		Routes: []config.RouteConfig{{
			Name:    "service",
			Enabled: true,
			Path:    "/hook/{id?}",
			Methods: []string{http.MethodPost},
			Defaults: config.DefaultsConfig{
				Args: map[string]string{"id": "demo"},
			},
			Validations: config.ValidationConfig{
				Args: map[string]config.ValidationRule{
					"id": {Type: "string", Required: false, Default: "demo"},
				},
				Headers: []config.NamedValidationRule{{Name: "X-Test", ValidationRule: config.ValidationRule{Type: "string"}}},
				Queries: []config.NamedValidationRule{{Name: "token", ValidationRule: config.ValidationRule{Type: "string"}}},
			},
			Modify: config.ModifyConfig{
				Headers: []config.ModifyRule{{Name: "X-Proxy-Route", Action: "set", Value: "{{route.name}}"}},
			},
			Targets: []config.TargetConfig{{Name: "target", URL: targetURL}},
		}},
	}
	config.ApplyDefaults(cfg)
	if err := config.Validate(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}
