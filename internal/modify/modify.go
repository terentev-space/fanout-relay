package modify

import (
	"net/http"
	"net/url"
	"strings"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
	relaytemplate "fanout-relay/internal/template"
)

func Args(args map[string]string, rules []config.ModifyRule, ctx *httpx.RequestContext) {
	for _, rule := range rules {
		value := relaytemplate.Render(rule.Value, ctx, nil)
		switch rule.Action {
		case "set":
			args[rule.Name] = value
		case "remove":
			delete(args, rule.Name)
		case "replace":
			args[rule.Name] = strings.ReplaceAll(args[rule.Name], rule.Old, rule.New)
		case "lowercase":
			args[rule.Name] = strings.ToLower(args[rule.Name])
		case "uppercase":
			args[rule.Name] = strings.ToUpper(args[rule.Name])
		case "trim":
			args[rule.Name] = strings.TrimSpace(args[rule.Name])
		}
	}
}

func Headers(headers http.Header, rules []config.ModifyRule, ctx *httpx.RequestContext) {
	for _, rule := range rules {
		value := relaytemplate.Render(rule.Value, ctx, nil)
		switch rule.Action {
		case "set":
			headers.Set(rule.Name, value)
		case "add", "append":
			headers.Add(rule.Name, value)
		case "remove":
			headers.Del(rule.Name)
		}
	}
}

func Queries(query url.Values, rules []config.ModifyRule, ctx *httpx.RequestContext) {
	for _, rule := range rules {
		value := relaytemplate.Render(rule.Value, ctx, nil)
		switch rule.Action {
		case "set":
			query.Set(rule.Name, value)
		case "add":
			query.Add(rule.Name, value)
		case "remove":
			query.Del(rule.Name)
		}
	}
}
