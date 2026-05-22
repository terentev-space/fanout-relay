package router

import "testing"

func TestPathMatchingRequiredAndOptionalArgs(t *testing.T) {
	pattern, err := CompilePattern("/webhooks/service1/{arg0}/{arg1?}")
	if err != nil {
		t.Fatal(err)
	}

	args, ok := pattern.Match("/webhooks/service1/abc/def", map[string]string{"arg1": "default"})
	if !ok {
		t.Fatal("expected match")
	}
	if args["arg0"] != "abc" || args["arg1"] != "def" {
		t.Fatalf("unexpected args: %#v", args)
	}
}

func TestOptionalArgUsesDefault(t *testing.T) {
	pattern, err := CompilePattern("/webhooks/service1/{arg0}/{arg1?}")
	if err != nil {
		t.Fatal(err)
	}

	args, ok := pattern.Match("/webhooks/service1/abc", map[string]string{"arg1": "fallback"})
	if !ok {
		t.Fatal("expected match")
	}
	if args["arg1"] != "fallback" {
		t.Fatalf("expected default arg1, got %q", args["arg1"])
	}
}

func TestOptionalArgUsesEmptyDefault(t *testing.T) {
	pattern, err := CompilePattern("/webhooks/service1/{arg0}/{arg1?}")
	if err != nil {
		t.Fatal(err)
	}

	args, ok := pattern.Match("/webhooks/service1/abc", nil)
	if !ok {
		t.Fatal("expected match")
	}
	if args["arg1"] != "" {
		t.Fatalf("expected empty arg1, got %q", args["arg1"])
	}
}

func TestPathMatchingRejectsMissingRequiredAndExtraSegments(t *testing.T) {
	pattern, err := CompilePattern("/webhooks/service1/{arg0}/{arg1?}")
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := pattern.Match("/webhooks/service1", nil); ok {
		t.Fatal("expected missing required arg to fail")
	}
	if _, ok := pattern.Match("/webhooks/service1/abc/def/extra", nil); ok {
		t.Fatal("expected extra segment to fail")
	}
}
