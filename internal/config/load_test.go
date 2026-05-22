package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	raw := []byte(`
server:
  listen: ":8081"
  trusted_proxies:
    - "127.0.0.1/32"
routes:
  - name: "service"
    enabled: true
    path: "/hook/{id}"
    methods: ["POST"]
    targets:
      - name: "target"
        url: "https://example.com/{id}"
`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != ":8081" {
		t.Fatalf("unexpected listen: %s", cfg.Server.Listen)
	}
	if cfg.Routes[0].Response.Mode != ResponseFirstSuccess {
		t.Fatalf("unexpected default response mode: %s", cfg.Routes[0].Response.Mode)
	}
	if cfg.Routes[0].Response.SuccessStatus != 200 {
		t.Fatalf("unexpected success status: %d", cfg.Routes[0].Response.SuccessStatus)
	}
	if cfg.UI.Path != "/_ui/" {
		t.Fatalf("unexpected ui path default: %s", cfg.UI.Path)
	}
}

func TestValidateRejectsInvalidRegex(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Listen: ":8080"},
		Routes: []RouteConfig{{
			Name:    "service",
			Enabled: true,
			Path:    "/hook/{id}",
			Validations: ValidationConfig{
				Args: map[string]ValidationRule{
					"id": {Regex: "["},
				},
			},
			Response: ResponseConfig{Mode: ResponseFirstSuccess, SuccessStatus: 200, FailStatus: 502},
			Targets:  []TargetConfig{{Name: "target", URL: "https://example.com/{id}", TimeoutSeconds: 1}},
		}},
	}
	if err := Validate(&cfg); err == nil {
		t.Fatal("expected invalid regex error")
	}
}

func TestValidateUI(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Listen: ":8080"},
		UI:     UIConfig{Enabled: true, Path: "/_ui/", AccessKey: " secret "},
		Routes: []RouteConfig{{
			Name:     "service",
			Enabled:  true,
			Path:     "/hook/{id}",
			Response: ResponseConfig{Mode: ResponseFirstSuccess, SuccessStatus: 200, FailStatus: 502},
			Targets:  []TargetConfig{{Name: "target", URL: "https://example.com/{id}", TimeoutSeconds: 1}},
		}},
	}
	ApplyDefaults(&cfg)
	if err := Validate(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.UI.AccessKey != "secret" {
		t.Fatalf("expected trimmed access key, got %q", cfg.UI.AccessKey)
	}
}

func TestValidateUIRejectsRouteConflict(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Listen: ":8080"},
		UI:     UIConfig{Enabled: true, Path: "/_ui/"},
		Routes: []RouteConfig{{
			Name:     "ui-conflict",
			Enabled:  true,
			Path:     "/_ui/{id}",
			Response: ResponseConfig{Mode: ResponseFirstSuccess, SuccessStatus: 200, FailStatus: 502},
			Targets:  []TargetConfig{{Name: "target", URL: "https://example.com/{id}", TimeoutSeconds: 1}},
		}},
	}
	ApplyDefaults(&cfg)
	if err := Validate(&cfg); err == nil {
		t.Fatal("expected ui route conflict")
	}
}
