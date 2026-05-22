package modify

import (
	"net/http"
	"net/url"
	"testing"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
)

func TestModifyHeaders(t *testing.T) {
	headers := http.Header{}
	headers.Set("X-Old", "old")
	ctx := &httpx.RequestContext{
		ID:      "req-1",
		Route:   &config.RouteConfig{Name: "service1"},
		Headers: headers,
	}
	rules := []config.ModifyRule{
		{Name: "X-New", Action: "set", Value: "{{route.name}}"},
		{Name: "X-New", Action: "append", Value: "extra"},
		{Name: "X-Old", Action: "remove"},
	}

	Headers(headers, rules, ctx)

	if got := headers.Get("X-New"); got != "service1" {
		t.Fatalf("unexpected X-New first value: %q", got)
	}
	if len(headers.Values("X-New")) != 2 {
		t.Fatalf("expected appended header value, got %#v", headers.Values("X-New"))
	}
	if headers.Get("X-Old") != "" {
		t.Fatal("expected X-Old to be removed")
	}
}

func TestModifyQueries(t *testing.T) {
	query := url.Values{}
	query.Set("remove_me", "1")
	ctx := &httpx.RequestContext{
		ID:    "req-1",
		Query: query,
		Args:  map[string]string{"arg0": "abc"},
	}
	rules := []config.ModifyRule{
		{Name: "proxied", Action: "set", Value: "1"},
		{Name: "multi", Action: "add", Value: "{{arg.arg0}}"},
		{Name: "multi", Action: "add", Value: "def"},
		{Name: "remove_me", Action: "remove"},
	}

	Queries(query, rules, ctx)

	if query.Get("proxied") != "1" {
		t.Fatalf("unexpected proxied value: %q", query.Get("proxied"))
	}
	if got := query["multi"]; len(got) != 2 || got[0] != "abc" || got[1] != "def" {
		t.Fatalf("unexpected multi values: %#v", got)
	}
	if query.Get("remove_me") != "" {
		t.Fatal("expected remove_me to be removed")
	}
}
