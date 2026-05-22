package template

import (
	"net/http"
	"net/url"
	"testing"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
)

func TestTemplateRendering(t *testing.T) {
	headers := http.Header{}
	headers.Set("User-Agent", "tester")
	ctx := &httpx.RequestContext{
		ID:       "req-1",
		Method:   "POST",
		Path:     "/hook/abc",
		ClientIP: "1.2.3.4",
		Route:    &config.RouteConfig{Name: "service1"},
		Args:     map[string]string{"arg0": "abc"},
		Headers:  headers,
		Query:    url.Values{"token": []string{"secret"}},
	}
	target := &config.TargetConfig{Name: "backend", URL: "https://backend.example.com/{arg0}"}

	rendered := Render("{{client.ip}} {{route.name}} {{arg.arg0}} {{query.token}} {{header.User-Agent}} {{target.name}}", ctx, target)
	want := "1.2.3.4 service1 abc secret tester backend"
	if rendered != want {
		t.Fatalf("unexpected render:\nwant %q\ngot  %q", want, rendered)
	}
}

func TestTargetURLRendering(t *testing.T) {
	ctx := &httpx.RequestContext{
		Args: map[string]string{
			"arg0": "ABC",
			"arg1": "hello world",
		},
		Route: &config.RouteConfig{Name: "service1"},
	}
	target := &config.TargetConfig{Name: "backend"}

	rendered := RenderTargetURL("https://backend.example.com/{{route.name}}/{arg0}/{arg1}", ctx, target)
	want := "https://backend.example.com/service1/ABC/hello%20world"
	if rendered != want {
		t.Fatalf("unexpected target URL:\nwant %q\ngot  %q", want, rendered)
	}
}
