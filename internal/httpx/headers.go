package httpx

import (
	"net/http"
	"strings"
)

var hopByHopHeaders = map[string]struct{}{
	"connection":          {},
	"keep-alive":          {},
	"proxy-authenticate":  {},
	"proxy-authorization": {},
	"te":                  {},
	"trailer":             {},
	"transfer-encoding":   {},
	"upgrade":             {},
}

func IsHopByHopHeader(name string) bool {
	_, ok := hopByHopHeaders[strings.ToLower(name)]
	return ok
}

func CloneHeadersWithoutHopByHop(src http.Header) http.Header {
	dst := http.Header{}
	for key, values := range src {
		if IsHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			dst.Add(key, value)
		}
	}
	return dst
}

func AddForwardedHeaders(headers http.Header, clientIP string) {
	if clientIP == "" {
		return
	}
	if headers.Get("X-Forwarded-For") == "" {
		headers.Set("X-Forwarded-For", clientIP)
	} else {
		headers.Set("X-Forwarded-For", headers.Get("X-Forwarded-For")+", "+clientIP)
	}
	if headers.Get("X-Real-IP") == "" {
		headers.Set("X-Real-IP", clientIP)
	}
}
