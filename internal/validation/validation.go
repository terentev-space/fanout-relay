package validation

import (
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"fanout-relay/internal/config"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

func IP(clientIP string, cfg config.IPValidationConfig) error {
	if cfg.Mode == "" || cfg.Mode == "off" {
		return nil
	}
	ip := net.ParseIP(clientIP)
	if ip == nil {
		return fmt.Errorf("Client IP %q is invalid", clientIP)
	}

	matched := false
	for _, raw := range cfg.Values {
		_, network, err := net.ParseCIDR(raw)
		if err != nil {
			return fmt.Errorf("IP validation CIDR %q is invalid", raw)
		}
		if network.Contains(ip) {
			matched = true
			break
		}
	}

	switch cfg.Mode {
	case "allow":
		if !matched {
			return fmt.Errorf("Client IP %s is not allowed", clientIP)
		}
	case "deny":
		if matched {
			return fmt.Errorf("Client IP %s is denied", clientIP)
		}
	default:
		return fmt.Errorf("Unknown IP validation mode %q", cfg.Mode)
	}
	return nil
}

func Args(args map[string]string, rules map[string]config.ValidationRule) error {
	for name, rule := range rules {
		value, ok := args[name]
		if !ok || value == "" {
			if rule.Default != "" {
				args[name] = rule.Default
				value = rule.Default
				ok = true
			}
		}
		if err := Value("Arg "+name, value, ok && value != "", rule); err != nil {
			return err
		}
	}
	return nil
}

func Headers(headers http.Header, rules []config.NamedValidationRule) error {
	for _, rule := range rules {
		value := headers.Get(rule.Name)
		if value == "" && rule.Default != "" {
			value = rule.Default
		}
		if err := Value("Header "+rule.Name, value, value != "", rule.ValidationRule); err != nil {
			return err
		}
	}
	return nil
}

func Queries(query url.Values, rules []config.NamedValidationRule) error {
	for _, rule := range rules {
		value := query.Get(rule.Name)
		if value == "" && rule.Default != "" {
			query.Set(rule.Name, rule.Default)
			value = rule.Default
		}
		if err := Value("Query "+rule.Name, value, value != "", rule.ValidationRule); err != nil {
			return err
		}
	}
	return nil
}

func Value(label, value string, present bool, rule config.ValidationRule) error {
	if rule.Required && !present {
		return fmt.Errorf("%s is required", label)
	}
	if !present {
		return nil
	}

	if err := validateType(label, value, rule.Type); err != nil {
		return err
	}
	if len(rule.Allowed) > 0 && !contains(rule.Allowed, value) {
		return fmt.Errorf("%s must be one of %s", label, strings.Join(rule.Allowed, ", "))
	}
	if rule.Regex != "" {
		matched, err := regexp.MatchString(rule.Regex, value)
		if err != nil {
			return fmt.Errorf("%s regex is invalid: %w", label, err)
		}
		if !matched {
			return fmt.Errorf("%s does not match required pattern", label)
		}
	}
	if rule.Equals != "" && value != rule.Equals {
		return fmt.Errorf("%s must equal %q", label, rule.Equals)
	}
	if rule.Contains != "" && !strings.Contains(value, rule.Contains) {
		return fmt.Errorf("%s must contain %q", label, rule.Contains)
	}
	if rule.MinLength != nil && len(value) < *rule.MinLength {
		return fmt.Errorf("%s length must be at least %d", label, *rule.MinLength)
	}
	if rule.MaxLength != nil && len(value) > *rule.MaxLength {
		return fmt.Errorf("%s length must be at most %d", label, *rule.MaxLength)
	}
	if rule.Min != nil || rule.Max != nil {
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("%s must be numeric", label)
		}
		if rule.Min != nil && number < *rule.Min {
			return fmt.Errorf("%s must be at least %v", label, *rule.Min)
		}
		if rule.Max != nil && number > *rule.Max {
			return fmt.Errorf("%s must be at most %v", label, *rule.Max)
		}
	}
	return nil
}

func validateType(label, value, typ string) error {
	switch typ {
	case "", "string":
		return nil
	case "int":
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			return fmt.Errorf("%s must be an int", label)
		}
	case "float":
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			return fmt.Errorf("%s must be a float", label)
		}
	case "bool":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("%s must be a bool", label)
		}
	case "uuid":
		if !uuidRegex.MatchString(value) {
			return fmt.Errorf("%s must be a uuid", label)
		}
	case "email":
		if _, err := mail.ParseAddress(value); err != nil {
			return fmt.Errorf("%s must be an email", label)
		}
	default:
		return fmt.Errorf("%s has unknown validation type %q", label, typ)
	}
	return nil
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
