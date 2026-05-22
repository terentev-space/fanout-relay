package forwarder

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fanout-relay/internal/config"
)

type recordedHTTPRequest struct {
	Method  string
	Path    string
	Query   url.Values
	Header  http.Header
	Body    string
	RawBody []byte
}

type targetRecorder struct {
	server   *httptest.Server
	requests chan recordedHTTPRequest
}

type logRecorder struct {
	server   *httptest.Server
	requests chan map[string]any
}

func newTargetRecorder(t *testing.T, status int, body string) *targetRecorder {
	t.Helper()
	recorder := &targetRecorder{requests: make(chan recordedHTTPRequest, 16)}
	recorder.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read target request body: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		recorder.requests <- recordedHTTPRequest{
			Method:  req.Method,
			Path:    req.URL.Path,
			Query:   req.URL.Query(),
			Header:  req.Header.Clone(),
			Body:    string(raw),
			RawBody: raw,
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(recorder.server.Close)
	return recorder
}

func newSlowTargetRecorder(t *testing.T, delay time.Duration, status int, body string) *targetRecorder {
	t.Helper()
	recorder := &targetRecorder{requests: make(chan recordedHTTPRequest, 16)}
	recorder.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read slow target request body: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		recorder.requests <- recordedHTTPRequest{
			Method:  req.Method,
			Path:    req.URL.Path,
			Query:   req.URL.Query(),
			Header:  req.Header.Clone(),
			Body:    string(raw),
			RawBody: raw,
		}
		time.Sleep(delay)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(recorder.server.Close)
	return recorder
}

func newLogRecorder(t *testing.T) *logRecorder {
	t.Helper()
	recorder := &logRecorder{requests: make(chan map[string]any, 16)}
	recorder.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		var payload map[string]any
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Errorf("decode log payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		recorder.requests <- payload
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(recorder.server.Close)
	return recorder
}

func writeTempConfig(t *testing.T, raw string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func startRelayFromYAML(t *testing.T, raw string) *httptest.Server {
	t.Helper()
	cfg, err := config.Load(writeTempConfig(t, raw))
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	relay, err := New(cfg)
	if err != nil {
		t.Fatalf("create relay: %v", err)
	}
	server := httptest.NewServer(relay)
	t.Cleanup(server.Close)
	return server
}

func mustNewRequest(t *testing.T, method, rawURL, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, rawURL, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	return req
}

func doRequest(t *testing.T, req *http.Request) (int, http.Header, string) {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("perform request: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return resp.StatusCode, resp.Header.Clone(), string(raw)
}

func requireRecordedRequest(t *testing.T, ch <-chan recordedHTTPRequest) recordedHTTPRequest {
	t.Helper()
	select {
	case req := <-ch:
		return req
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for target request")
		return recordedHTTPRequest{}
	}
}

func requireNoRecordedRequest(t *testing.T, ch <-chan recordedHTTPRequest) {
	t.Helper()
	select {
	case req := <-ch:
		t.Fatalf("unexpected target request: %+v", req)
	case <-time.After(100 * time.Millisecond):
	}
}

func requireLogPayload(t *testing.T, ch <-chan map[string]any) map[string]any {
	t.Helper()
	select {
	case payload := <-ch:
		return payload
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for log payload")
		return nil
	}
}

func requireNoLogPayload(t *testing.T, ch <-chan map[string]any) {
	t.Helper()
	select {
	case payload := <-ch:
		t.Fatalf("unexpected log payload: %+v", payload)
	case <-time.After(100 * time.Millisecond):
	}
}

func requireJSONError(t *testing.T, body, wantError string) {
	t.Helper()
	var payload struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("decode error response %q: %v", body, err)
	}
	if payload.Error != wantError {
		t.Fatalf("expected error %q, got %q with message %q", wantError, payload.Error, payload.Message)
	}
}

func localClientIP(t *testing.T, serverURL string) string {
	t.Helper()
	parsed, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	conn, err := net.Dial("tcp", parsed.Host)
	if err != nil {
		t.Fatalf("dial relay: %v", err)
	}
	defer conn.Close()
	host, _, err := net.SplitHostPort(conn.LocalAddr().String())
	if err != nil {
		t.Fatalf("split local addr: %v", err)
	}
	return host
}

func TestIntegrationForwardingValidationModifyAndLogging(t *testing.T) {
	target := newTargetRecorder(t, http.StatusCreated, "created downstream")
	logs := newLogRecorder(t)

	yaml := fmt.Sprintf(`
server:
  listen: ":0"
  max_body_size_mb: 1
  trusted_proxies:
    - "127.0.0.1/32"
    - "::1/128"
routes:
  - name: "service1"
    enabled: true
    path: "/webhooks/service1/{arg0}/{arg1?}"
    methods: ["POST"]
    defaults:
      args:
        arg1: "fallback"
    response:
      mode: "first_success"
      fail_status: 599
    validations:
      args:
        arg0:
          type: "string"
          required: true
          min_length: 2
          max_length: 64
          regex: "^[a-zA-Z0-9_-]+$"
        arg1:
          type: "string"
          required: false
          max_length: 128
      headers:
        - name: "X-Service-Signature"
          required: true
          regex: "^[a-f0-9]{64}$"
      queries:
        - name: "token"
          required: true
          type: "string"
          min_length: 10
    modify:
      args:
        - name: "arg0"
          action: "lowercase"
      headers:
        - name: "X-Original-Remote-Addr"
          action: "set"
          value: "{{client.ip}}"
        - name: "X-Proxy-Route"
          action: "set"
          value: "{{route.name}}"
        - name: "X-Remove-Me"
          action: "remove"
      queries:
        - name: "proxied"
          action: "set"
          value: "1"
    targets:
      - name: "backend-1"
        url: "%s/api/{arg0}/{arg1}?target=one"
        timeout_seconds: 2
        logs:
          success:
            url: "%s"
            mode: "full"
          fail:
            url: "%s"
            mode: "message_url"
`, target.server.URL, logs.server.URL, logs.server.URL)
	relay := startRelayFromYAML(t, yaml)

	body := `{"hello":"world"}`
	req := mustNewRequest(t, http.MethodPost, relay.URL+"/webhooks/service1/MixedCase/Value%20Two?token=0123456789&keep=abc", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "integration-test")
	req.Header.Set("X-Service-Signature", strings.Repeat("a", 64))
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.2")
	req.Header.Set("X-Real-IP", "198.51.100.7")
	req.Header.Set("X-Remove-Me", "remove")
	req.Header.Set("Te", "trailers")

	status, _, responseBody := doRequest(t, req)
	if status != http.StatusCreated {
		t.Fatalf("expected relay to return target status 201, got %d with body %q", status, responseBody)
	}
	if responseBody != "created downstream" {
		t.Fatalf("expected target body, got %q", responseBody)
	}

	targetReq := requireRecordedRequest(t, target.requests)
	if targetReq.Method != http.MethodPost {
		t.Fatalf("expected forwarded POST, got %s", targetReq.Method)
	}
	if targetReq.Path != "/api/mixedcase/Value Two" {
		t.Fatalf("unexpected target path: %q", targetReq.Path)
	}
	if targetReq.Body != body {
		t.Fatalf("expected body %q, got %q", body, targetReq.Body)
	}
	if got := targetReq.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type to be forwarded, got %q", got)
	}
	if got := targetReq.Header.Get("X-Forwarded-For"); got != "203.0.113.9, 10.0.0.2, 203.0.113.9" {
		t.Fatalf("unexpected X-Forwarded-For: %q", got)
	}
	if got := targetReq.Header.Get("X-Real-IP"); got != "198.51.100.7" {
		t.Fatalf("existing X-Real-IP should be preserved, got %q", got)
	}
	if got := targetReq.Header.Get("X-Original-Remote-Addr"); got != "203.0.113.9" {
		t.Fatalf("unexpected X-Original-Remote-Addr: %q", got)
	}
	if got := targetReq.Header.Get("X-Proxy-Route"); got != "service1" {
		t.Fatalf("unexpected X-Proxy-Route: %q", got)
	}
	if got := targetReq.Header.Get("X-Remove-Me"); got != "" {
		t.Fatalf("expected X-Remove-Me to be removed, got %q", got)
	}
	if got := targetReq.Header.Get("Te"); got != "" {
		t.Fatalf("expected hop-by-hop TE header to be removed, got %q", got)
	}
	if got := targetReq.Query.Get("target"); got != "one" {
		t.Fatalf("expected target query to remain, got %q", got)
	}
	if got := targetReq.Query.Get("token"); got != "0123456789" {
		t.Fatalf("expected original token query, got %q", got)
	}
	if got := targetReq.Query.Get("keep"); got != "abc" {
		t.Fatalf("expected original keep query, got %q", got)
	}
	if got := targetReq.Query.Get("proxied"); got != "1" {
		t.Fatalf("expected modified proxied query, got %q", got)
	}

	logPayload := requireLogPayload(t, logs.requests)
	if logPayload["status"] != "success" || logPayload["route"] != "service1" || logPayload["target"] != "backend-1" {
		t.Fatalf("unexpected success log payload: %+v", logPayload)
	}
	if logPayload["client_ip"] != "203.0.113.9" || logPayload["method"] != http.MethodPost || logPayload["body"] != body {
		t.Fatalf("expected full log payload to include request details, got %+v", logPayload)
	}
	if _, ok := logPayload["request_id"].(string); !ok {
		t.Fatalf("expected request_id in log payload, got %+v", logPayload)
	}
}

func TestIntegrationValidationFailuresDoNotForward(t *testing.T) {
	target := newTargetRecorder(t, http.StatusOK, "ok")
	logs := newLogRecorder(t)

	yaml := fmt.Sprintf(`
server:
  listen: ":0"
  max_body_size_mb: 1
routes:
  - name: "service1"
    enabled: true
    path: "/webhooks/service1/{arg0}"
    methods: ["POST"]
    validations:
      args:
        arg0:
          required: true
          regex: "^[a-z]+$"
      headers:
        - name: "X-Service-Signature"
          required: true
          regex: "^[a-f0-9]{64}$"
      queries:
        - name: "token"
          required: true
          min_length: 10
    targets:
      - name: "backend-1"
        url: "%s/{arg0}"
        logs:
          fail:
            url: "%s"
            mode: "message"
`, target.server.URL, logs.server.URL)
	relay := startRelayFromYAML(t, yaml)

	cases := []struct {
		name      string
		method    string
		path      string
		signature string
	}{
		{
			name:      "method",
			method:    http.MethodGet,
			path:      "/webhooks/service1/valid?token=0123456789",
			signature: strings.Repeat("a", 64),
		},
		{
			name:      "arg",
			method:    http.MethodPost,
			path:      "/webhooks/service1/INVALID?token=0123456789",
			signature: strings.Repeat("a", 64),
		},
		{
			name:      "header",
			method:    http.MethodPost,
			path:      "/webhooks/service1/valid?token=0123456789",
			signature: "",
		},
		{
			name:      "query",
			method:    http.MethodPost,
			path:      "/webhooks/service1/valid?token=short",
			signature: strings.Repeat("a", 64),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := mustNewRequest(t, tc.method, relay.URL+tc.path, "payload")
			if tc.signature != "" {
				req.Header.Set("X-Service-Signature", tc.signature)
			}
			status, _, body := doRequest(t, req)
			if status != http.StatusBadRequest {
				t.Fatalf("expected 400 validation failure, got %d with body %q", status, body)
			}
			requireJSONError(t, body, "validation_failed")
			requireNoRecordedRequest(t, target.requests)

			logPayload := requireLogPayload(t, logs.requests)
			if logPayload["status"] != "fail" || logPayload["reason"] != "validation_failed" || logPayload["target"] != "backend-1" {
				t.Fatalf("unexpected validation fail log payload: %+v", logPayload)
			}
		})
	}
}

func TestIntegrationRouteErrorsDefaultsAndBodyLimit(t *testing.T) {
	target := newTargetRecorder(t, http.StatusOK, "ok")
	yaml := fmt.Sprintf(`
server:
  listen: ":0"
  max_body_size_mb: 1
routes:
  - name: "service1"
    enabled: true
    path: "/hooks/{id}/{optional?}"
    methods: ["POST"]
    defaults:
      args:
        optional: "default-value"
    targets:
      - name: "backend-1"
        url: "%s/{id}/{optional}"
`, target.server.URL)
	relay := startRelayFromYAML(t, yaml)

	status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/missing/path", "payload"))
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown route, got %d with body %q", status, body)
	}
	requireJSONError(t, body, "route_not_found")
	requireNoRecordedRequest(t, target.requests)

	status, _, body = doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hooks/id/default/extra", "payload"))
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for extra path segment, got %d with body %q", status, body)
	}
	requireJSONError(t, body, "route_not_found")
	requireNoRecordedRequest(t, target.requests)

	status, _, body = doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hooks/id", "payload"))
	if status != http.StatusOK {
		t.Fatalf("expected success with optional default, got %d with body %q", status, body)
	}
	targetReq := requireRecordedRequest(t, target.requests)
	if targetReq.Path != "/id/default-value" {
		t.Fatalf("expected optional arg default in target path, got %q", targetReq.Path)
	}

	largeBody := strings.Repeat("x", 1024*1024+1)
	status, _, body = doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hooks/id", largeBody))
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 body_too_large, got %d with body %q", status, body)
	}
	requireJSONError(t, body, "body_too_large")
	requireNoRecordedRequest(t, target.requests)
}

func TestIntegrationResponseModes(t *testing.T) {
	t.Run("first_success_falls_back_to_second_target", func(t *testing.T) {
		first := newTargetRecorder(t, http.StatusInternalServerError, "first failed")
		second := newTargetRecorder(t, http.StatusCreated, "second ok")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    methods: ["POST"]
    response:
      mode: "first_success"
      fail_status: 598
    targets:
      - name: "first"
        url: "%s/first"
      - name: "second"
        url: "%s/second"
`, first.server.URL, second.server.URL)
		relay := startRelayFromYAML(t, yaml)

		status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
		if status != http.StatusCreated || body != "second ok" {
			t.Fatalf("expected second target response, got status %d body %q", status, body)
		}
		requireRecordedRequest(t, first.requests)
		requireRecordedRequest(t, second.requests)
	})

	t.Run("first_success_returns_fail_status_when_all_targets_fail", func(t *testing.T) {
		first := newTargetRecorder(t, http.StatusInternalServerError, "first failed")
		second := newTargetRecorder(t, http.StatusBadGateway, "second failed")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    response:
      mode: "first_success"
      fail_status: 598
    targets:
      - name: "first"
        url: "%s/first"
      - name: "second"
        url: "%s/second"
`, first.server.URL, second.server.URL)
		relay := startRelayFromYAML(t, yaml)

		status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
		if status != 598 {
			t.Fatalf("expected configured fail status 598, got %d with body %q", status, body)
		}
		requireJSONError(t, body, "forward_failed")
		requireRecordedRequest(t, first.requests)
		requireRecordedRequest(t, second.requests)
	})

	t.Run("all_success_requires_every_target_to_succeed", func(t *testing.T) {
		first := newTargetRecorder(t, http.StatusNoContent, "")
		second := newTargetRecorder(t, http.StatusInternalServerError, "bad")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    response:
      mode: "all_success"
      success_status: 204
      fail_status: 597
    targets:
      - name: "first"
        url: "%s/first"
      - name: "second"
        url: "%s/second"
`, first.server.URL, second.server.URL)
		relay := startRelayFromYAML(t, yaml)

		status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
		if status != 597 {
			t.Fatalf("expected all_success fail status 597, got %d with body %q", status, body)
		}
		requireJSONError(t, body, "forward_failed")
		requireRecordedRequest(t, first.requests)
		requireRecordedRequest(t, second.requests)
	})

	t.Run("always_200_hides_target_failure_from_client", func(t *testing.T) {
		target := newTargetRecorder(t, http.StatusInternalServerError, "bad")
		logs := newLogRecorder(t)
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    response:
      mode: "always_200"
      success_status: 202
    targets:
      - name: "backend"
        url: "%s/fail"
        logs:
          fail:
            url: "%s"
            mode: "message_url"
`, target.server.URL, logs.server.URL)
		relay := startRelayFromYAML(t, yaml)

		status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
		if status != http.StatusAccepted || !strings.Contains(body, `"status":"ok"`) {
			t.Fatalf("expected always_200 success response, got status %d body %q", status, body)
		}
		requireRecordedRequest(t, target.requests)
		logPayload := requireLogPayload(t, logs.requests)
		if logPayload["status"] != "fail" || logPayload["reason"] != "target_status_failed" {
			t.Fatalf("unexpected fail log payload: %+v", logPayload)
		}
	})

	t.Run("aggregate_returns_result_for_each_target", func(t *testing.T) {
		first := newTargetRecorder(t, http.StatusOK, "ok")
		second := newTargetRecorder(t, http.StatusInternalServerError, "bad")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    response:
      mode: "aggregate"
    targets:
      - name: "first"
        url: "%s/first"
      - name: "second"
        url: "%s/second"
`, first.server.URL, second.server.URL)
		relay := startRelayFromYAML(t, yaml)

		status, header, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
		if status != http.StatusOK {
			t.Fatalf("expected aggregate 200, got %d with body %q", status, body)
		}
		if got := header.Get("Content-Type"); !strings.Contains(got, "application/json") {
			t.Fatalf("expected json aggregate response, got content-type %q", got)
		}
		var payload struct {
			Route   string `json:"route"`
			Results []struct {
				Target     string  `json:"target"`
				Success    bool    `json:"success"`
				StatusCode int     `json:"status_code"`
				Error      *string `json:"error"`
			} `json:"results"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatalf("decode aggregate response: %v", err)
		}
		if payload.Route != "service1" || len(payload.Results) != 2 {
			t.Fatalf("unexpected aggregate payload: %+v", payload)
		}
		if payload.Results[0].Target != "first" || !payload.Results[0].Success || payload.Results[0].StatusCode != http.StatusOK {
			t.Fatalf("unexpected first aggregate result: %+v", payload.Results[0])
		}
		if payload.Results[1].Target != "second" || payload.Results[1].Success || payload.Results[1].StatusCode != http.StatusInternalServerError || payload.Results[1].Error == nil {
			t.Fatalf("unexpected second aggregate result: %+v", payload.Results[1])
		}
		requireRecordedRequest(t, first.requests)
		requireRecordedRequest(t, second.requests)
	})
}

func TestIntegrationSourceIPTrustedProxiesAndIPValidation(t *testing.T) {
	t.Run("untrusted_remote_ignores_spoofed_forwarded_headers", func(t *testing.T) {
		target := newTargetRecorder(t, http.StatusOK, "ok")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    validations:
      ips:
        mode: "deny"
        values: ["203.0.113.0/24"]
    modify:
      headers:
        - name: "X-Original-Remote-Addr"
          action: "set"
          value: "{{client.ip}}"
    targets:
      - name: "backend"
        url: "%s/hook"
`, target.server.URL)
		relay := startRelayFromYAML(t, yaml)
		actualClientIP := localClientIP(t, relay.URL)

		req := mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload")
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
		req.Header.Set("X-Real-IP", "203.0.113.10")
		status, _, body := doRequest(t, req)
		if status != http.StatusOK {
			t.Fatalf("expected spoofed XFF to be ignored by untrusted remote, got status %d body %q", status, body)
		}
		targetReq := requireRecordedRequest(t, target.requests)
		if got := targetReq.Header.Get("X-Original-Remote-Addr"); got != actualClientIP {
			t.Fatalf("expected actual client IP %q, got %q", actualClientIP, got)
		}
	})

	t.Run("trusted_remote_uses_first_forwarded_for_ip", func(t *testing.T) {
		target := newTargetRecorder(t, http.StatusOK, "ok")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
  trusted_proxies:
    - "127.0.0.1/32"
    - "::1/128"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    validations:
      ips:
        mode: "allow"
        values: ["203.0.113.0/24"]
    modify:
      headers:
        - name: "X-Original-Remote-Addr"
          action: "set"
          value: "{{client.ip}}"
    targets:
      - name: "backend"
        url: "%s/hook"
`, target.server.URL)
		relay := startRelayFromYAML(t, yaml)

		req := mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload")
		req.Header.Set("X-Forwarded-For", "203.0.113.9, 198.51.100.5")
		status, _, body := doRequest(t, req)
		if status != http.StatusOK {
			t.Fatalf("expected trusted XFF to satisfy IP allow validation, got status %d body %q", status, body)
		}
		targetReq := requireRecordedRequest(t, target.requests)
		if got := targetReq.Header.Get("X-Original-Remote-Addr"); got != "203.0.113.9" {
			t.Fatalf("expected first XFF IP, got %q", got)
		}
	})

	t.Run("trusted_remote_falls_back_to_x_real_ip", func(t *testing.T) {
		target := newTargetRecorder(t, http.StatusOK, "ok")
		yaml := fmt.Sprintf(`
server:
  listen: ":0"
  trusted_proxies:
    - "127.0.0.1/32"
    - "::1/128"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    validations:
      ips:
        mode: "allow"
        values: ["198.51.100.0/24"]
    modify:
      headers:
        - name: "X-Original-Remote-Addr"
          action: "set"
          value: "{{client.ip}}"
    targets:
      - name: "backend"
        url: "%s/hook"
`, target.server.URL)
		relay := startRelayFromYAML(t, yaml)

		req := mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload")
		req.Header.Set("X-Forwarded-For", "not-an-ip")
		req.Header.Set("X-Real-IP", "198.51.100.7")
		status, _, body := doRequest(t, req)
		if status != http.StatusOK {
			t.Fatalf("expected X-Real-IP fallback to satisfy IP allow validation, got status %d body %q", status, body)
		}
		targetReq := requireRecordedRequest(t, target.requests)
		if got := targetReq.Header.Get("X-Original-Remote-Addr"); got != "198.51.100.7" {
			t.Fatalf("expected X-Real-IP fallback, got %q", got)
		}
	})
}

func TestIntegrationTargetTimeout(t *testing.T) {
	target := newSlowTargetRecorder(t, 1500*time.Millisecond, http.StatusOK, "too late")
	yaml := fmt.Sprintf(`
server:
  listen: ":0"
routes:
  - name: "service1"
    enabled: true
    path: "/hook"
    response:
      mode: "first_success"
      fail_status: 596
    targets:
      - name: "slow"
        url: "%s/hook"
        timeout_seconds: 1
`, target.server.URL)
	relay := startRelayFromYAML(t, yaml)

	status, _, body := doRequest(t, mustNewRequest(t, http.MethodPost, relay.URL+"/hook", "payload"))
	if status != 596 {
		t.Fatalf("expected configured fail status after target timeout, got %d with body %q", status, body)
	}
	requireJSONError(t, body, "forward_failed")
	requireRecordedRequest(t, target.requests)
}
