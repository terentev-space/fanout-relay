package template

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
)

var (
	varPattern      = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)
	shortArgPattern = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)
)

func Render(input string, ctx *httpx.RequestContext, target *config.TargetConfig) string {
	return varPattern.ReplaceAllStringFunc(input, func(match string) string {
		parts := varPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return ""
		}
		return lookup(parts[1], ctx, target)
	})
}

func RenderTargetURL(input string, ctx *httpx.RequestContext, target *config.TargetConfig) string {
	rendered := Render(input, ctx, target)
	return shortArgPattern.ReplaceAllStringFunc(rendered, func(match string) string {
		parts := shortArgPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return ""
		}
		return url.PathEscape(ctx.Args[parts[1]])
	})
}

func lookup(name string, ctx *httpx.RequestContext, target *config.TargetConfig) string {
	now := time.Now().UTC()
	switch name {
	case "request.id":
		return ctx.ID
	case "request.method":
		return ctx.Method
	case "request.path":
		return ctx.Path
	case "request.url":
		return ctx.RawURL
	case "request.query.raw":
		return ctx.RawQuery
	case "request.body":
		return string(ctx.Body)
	case "client.ip":
		return ctx.ClientIP
	case "client.port":
		return ctx.ClientPort
	case "route.name":
		if ctx.Route == nil {
			return ""
		}
		return ctx.Route.Name
	case "target.name":
		if target == nil {
			return ""
		}
		return target.Name
	case "target.url":
		if target == nil {
			return ""
		}
		return target.URL
	case "time.unix":
		return strconv.FormatInt(now.Unix(), 10)
	case "time.iso":
		return now.Format(time.RFC3339)
	}

	if strings.HasPrefix(name, "arg.") {
		return ctx.Args[strings.TrimPrefix(name, "arg.")]
	}
	if strings.HasPrefix(name, "header.") {
		return ctx.Headers.Get(strings.TrimPrefix(name, "header."))
	}
	if strings.HasPrefix(name, "query.") {
		return ctx.Query.Get(strings.TrimPrefix(name, "query."))
	}
	return ""
}
