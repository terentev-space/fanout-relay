package config

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
)

var validationTypes = map[string]struct{}{
	"":       {},
	"string": {},
	"int":    {},
	"float":  {},
	"bool":   {},
	"uuid":   {},
	"email":  {},
}

var responseModes = map[string]struct{}{
	ResponseFirstSuccess: {},
	ResponseAllSuccess:   {},
	ResponseAlways200:    {},
	ResponseAggregate:    {},
}

var logModes = map[string]struct{}{
	LogOff:        {},
	LogMessage:    {},
	LogMessageURL: {},
	LogFull:       {},
}

var argActions = map[string]struct{}{
	"set":       {},
	"remove":    {},
	"replace":   {},
	"lowercase": {},
	"uppercase": {},
	"trim":      {},
}

var headerActions = map[string]struct{}{
	"set":    {},
	"add":    {},
	"append": {},
	"remove": {},
}

var queryActions = map[string]struct{}{
	"set":    {},
	"add":    {},
	"remove": {},
}

func Validate(cfg *Config) error {
	if strings.TrimSpace(cfg.Server.Listen) == "" {
		return fmt.Errorf("server.listen is required")
	}
	for _, cidr := range cfg.Server.TrustedProxies {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return fmt.Errorf("trusted proxy %q is invalid CIDR: %w", cidr, err)
		}
	}
	if err := validateUI(cfg); err != nil {
		return err
	}

	routeNames := map[string]struct{}{}
	for i := range cfg.Routes {
		route := &cfg.Routes[i]
		if err := validateRoute(route, routeNames); err != nil {
			return err
		}
	}
	return nil
}

func validateUI(cfg *Config) error {
	cfg.UI.Path = strings.TrimSpace(cfg.UI.Path)
	cfg.UI.AccessKey = strings.TrimSpace(cfg.UI.AccessKey)
	if !cfg.UI.Enabled {
		return nil
	}
	if cfg.UI.Path == "" {
		return fmt.Errorf("ui.path is required when ui.enabled is true")
	}
	if !strings.HasPrefix(cfg.UI.Path, "/") {
		return fmt.Errorf("ui.path must start with /")
	}
	if !strings.HasSuffix(cfg.UI.Path, "/") {
		return fmt.Errorf("ui.path must end with /")
	}
	if cfg.UI.Path == "/" {
		return fmt.Errorf("ui.path cannot be /")
	}
	for _, route := range cfg.Routes {
		if !route.Enabled {
			continue
		}
		routePath := strings.TrimSpace(route.Path)
		if routePath == strings.TrimSuffix(cfg.UI.Path, "/") || strings.HasPrefix(routePath, cfg.UI.Path) {
			return fmt.Errorf("ui.path %q conflicts with route %q path %q", cfg.UI.Path, route.Name, route.Path)
		}
	}
	return nil
}

func validateRoute(route *RouteConfig, routeNames map[string]struct{}) error {
	if strings.TrimSpace(route.Name) == "" {
		return fmt.Errorf("route.name is required")
	}
	if _, ok := routeNames[route.Name]; ok {
		return fmt.Errorf("route %q is duplicated", route.Name)
	}
	routeNames[route.Name] = struct{}{}
	if strings.TrimSpace(route.Path) == "" {
		return fmt.Errorf("route %q path is required", route.Name)
	}
	if _, ok := responseModes[route.Response.Mode]; !ok {
		return fmt.Errorf("route %q has unknown response mode %q", route.Name, route.Response.Mode)
	}
	if len(route.Targets) == 0 {
		return fmt.Errorf("route %q must have at least one target", route.Name)
	}

	if err := validateValidationConfig(route.Name, route.Validations); err != nil {
		return err
	}
	if err := validateModifyConfig(route.Name, route.Modify); err != nil {
		return err
	}

	targetNames := map[string]struct{}{}
	for i := range route.Targets {
		target := &route.Targets[i]
		if strings.TrimSpace(target.Name) == "" {
			return fmt.Errorf("route %q target.name is required", route.Name)
		}
		if _, ok := targetNames[target.Name]; ok {
			return fmt.Errorf("route %q target %q is duplicated", route.Name, target.Name)
		}
		targetNames[target.Name] = struct{}{}
		if err := validateTargetURL(target.URL); err != nil {
			return fmt.Errorf("route %q target %q url is invalid: %w", route.Name, target.Name, err)
		}
		if err := validateLog(route.Name, target.Name, "success", target.Logs.Success); err != nil {
			return err
		}
		if err := validateLog(route.Name, target.Name, "fail", target.Logs.Fail); err != nil {
			return err
		}
	}
	return nil
}

func validateValidationConfig(routeName string, cfg ValidationConfig) error {
	if cfg.IPs.Mode != "off" && cfg.IPs.Mode != "allow" && cfg.IPs.Mode != "deny" {
		return fmt.Errorf("route %q has unknown ip validation mode %q", routeName, cfg.IPs.Mode)
	}
	for _, cidr := range cfg.IPs.Values {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return fmt.Errorf("route %q ip value %q is invalid CIDR: %w", routeName, cidr, err)
		}
	}
	for name, rule := range cfg.Args {
		if err := validateRule(routeName, "arg "+name, rule); err != nil {
			return err
		}
	}
	for _, rule := range cfg.Headers {
		if strings.TrimSpace(rule.Name) == "" {
			return fmt.Errorf("route %q header validation name is required", routeName)
		}
		if err := validateRule(routeName, "header "+rule.Name, rule.ValidationRule); err != nil {
			return err
		}
	}
	for _, rule := range cfg.Queries {
		if strings.TrimSpace(rule.Name) == "" {
			return fmt.Errorf("route %q query validation name is required", routeName)
		}
		if err := validateRule(routeName, "query "+rule.Name, rule.ValidationRule); err != nil {
			return err
		}
	}
	return nil
}

func validateRule(routeName, label string, rule ValidationRule) error {
	if _, ok := validationTypes[rule.Type]; !ok {
		return fmt.Errorf("route %q %s has unknown validation type %q", routeName, label, rule.Type)
	}
	if rule.Regex != "" {
		if _, err := regexp.Compile(rule.Regex); err != nil {
			return fmt.Errorf("route %q %s regex is invalid: %w", routeName, label, err)
		}
	}
	return nil
}

func validateModifyConfig(routeName string, cfg ModifyConfig) error {
	for _, rule := range cfg.Args {
		if _, ok := argActions[rule.Action]; !ok {
			return fmt.Errorf("route %q arg modify %q has unknown action %q", routeName, rule.Name, rule.Action)
		}
	}
	for _, rule := range cfg.Headers {
		if _, ok := headerActions[rule.Action]; !ok {
			return fmt.Errorf("route %q header modify %q has unknown action %q", routeName, rule.Name, rule.Action)
		}
	}
	for _, rule := range cfg.Queries {
		if _, ok := queryActions[rule.Action]; !ok {
			return fmt.Errorf("route %q query modify %q has unknown action %q", routeName, rule.Name, rule.Action)
		}
	}
	return nil
}

func validateLog(routeName, targetName, kind string, log LogEndpointConfig) error {
	if _, ok := logModes[log.Mode]; !ok {
		return fmt.Errorf("route %q target %q %s log has unknown mode %q", routeName, targetName, kind, log.Mode)
	}
	if log.Mode != LogOff && strings.TrimSpace(log.URL) == "" {
		return fmt.Errorf("route %q target %q %s log url is required", routeName, targetName, kind)
	}
	if log.URL != "" {
		parsed, err := url.Parse(log.URL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("route %q target %q %s log url is invalid", routeName, targetName, kind)
		}
	}
	return nil
}

func validateTargetURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("target url is required")
	}
	sanitized := regexp.MustCompile(`\{\{[^}]+\}\}`).ReplaceAllString(raw, "x")
	sanitized = regexp.MustCompile(`\{[^}]+\}`).ReplaceAllString(sanitized, "x")
	parsed, err := url.Parse(sanitized)
	if err != nil {
		return err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("must be absolute URL")
	}
	return nil
}
