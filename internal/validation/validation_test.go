package validation

import (
	"net/http"
	"net/url"
	"testing"

	"fanout-relay/internal/config"
)

func TestValidateArgs(t *testing.T) {
	minLen := 2
	maxLen := 4
	args := map[string]string{"id": "ab"}
	rules := map[string]config.ValidationRule{
		"id": {
			Type:      "string",
			Required:  true,
			Regex:     "^[a-z]+$",
			MinLength: &minLen,
			MaxLength: &maxLen,
		},
	}
	if err := Args(args, rules); err != nil {
		t.Fatal(err)
	}

	args["id"] = "a"
	if err := Args(args, rules); err == nil {
		t.Fatal("expected min length error")
	}
}

func TestValidateHeaders(t *testing.T) {
	headers := http.Header{}
	headers.Set("X-Service-Signature", "abcdef")
	rules := []config.NamedValidationRule{{
		Name: "X-Service-Signature",
		ValidationRule: config.ValidationRule{
			Required: true,
			Regex:    "^[a-f]+$",
		},
	}}
	if err := Headers(headers, rules); err != nil {
		t.Fatal(err)
	}

	headers.Del("X-Service-Signature")
	if err := Headers(headers, rules); err == nil {
		t.Fatal("expected required header error")
	}
}

func TestValidateQueries(t *testing.T) {
	minLen := 10
	query := url.Values{"token": []string{"0123456789"}}
	rules := []config.NamedValidationRule{{
		Name: "token",
		ValidationRule: config.ValidationRule{
			Type:      "string",
			Required:  true,
			MinLength: &minLen,
		},
	}}
	if err := Queries(query, rules); err != nil {
		t.Fatal(err)
	}

	query.Set("token", "short")
	if err := Queries(query, rules); err == nil {
		t.Fatal("expected query length error")
	}
}

func TestIPAllowDeny(t *testing.T) {
	allow := config.IPValidationConfig{Mode: "allow", Values: []string{"10.0.0.0/8"}}
	if err := IP("10.1.2.3", allow); err != nil {
		t.Fatal(err)
	}
	if err := IP("192.168.1.1", allow); err == nil {
		t.Fatal("expected allow failure")
	}

	deny := config.IPValidationConfig{Mode: "deny", Values: []string{"192.168.0.0/16"}}
	if err := IP("10.1.2.3", deny); err != nil {
		t.Fatal(err)
	}
	if err := IP("192.168.1.1", deny); err == nil {
		t.Fatal("expected deny failure")
	}
}
