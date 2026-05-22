package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	ApplyDefaults(&cfg)
	if err := Validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func ApplyDefaults(cfg *Config) {
	if cfg.Server.Listen == "" {
		cfg.Server.Listen = ":8080"
	}
	if cfg.Server.ReadHeaderTimeoutSeconds == 0 {
		cfg.Server.ReadHeaderTimeoutSeconds = 10
	}
	if cfg.Server.RequestTimeoutSeconds == 0 {
		cfg.Server.RequestTimeoutSeconds = 30
	}
	if cfg.Server.MaxBodySizeMB == 0 {
		cfg.Server.MaxBodySizeMB = 10
	}
	if cfg.UI.Path == "" {
		cfg.UI.Path = "/_ui/"
	}

	for i := range cfg.Routes {
		route := &cfg.Routes[i]
		if route.Defaults.Args == nil {
			route.Defaults.Args = map[string]string{}
		}
		if route.Response.Mode == "" {
			route.Response.Mode = ResponseFirstSuccess
		}
		if route.Response.SuccessStatus == 0 {
			route.Response.SuccessStatus = 200
		}
		if route.Response.FailStatus == 0 {
			route.Response.FailStatus = 502
		}
		if route.Validations.IPs.Mode == "" {
			route.Validations.IPs.Mode = "off"
		}
		for j := range route.Targets {
			if route.Targets[j].TimeoutSeconds == 0 {
				route.Targets[j].TimeoutSeconds = cfg.Server.RequestTimeoutSeconds
			}
			applyLogDefault(&route.Targets[j].Logs.Success)
			applyLogDefault(&route.Targets[j].Logs.Fail)
		}
	}
}

func applyLogDefault(log *LogEndpointConfig) {
	if log.Mode == "" {
		log.Mode = LogOff
	}
}
