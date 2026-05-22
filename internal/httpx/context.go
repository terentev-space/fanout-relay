package httpx

import (
	"net/http"
	"net/url"

	"fanout-relay/internal/config"
)

type RequestContext struct {
	ID         string
	Method     string
	Path       string
	RawURL     string
	RawQuery   string
	Body       []byte
	ClientIP   string
	ClientPort string
	Route      *config.RouteConfig
	Args       map[string]string
	Headers    http.Header
	Query      url.Values
}
