package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
)

const maxFullLogBody = 32 * 1024

type ExternalLogger struct {
	client *http.Client
}

type Event struct {
	Status     string
	Reason     string
	Error      string
	TargetURL  string
	StatusCode int
}

func New() *ExternalLogger {
	return &ExternalLogger{
		client: &http.Client{Timeout: 3 * time.Second},
	}
}

func Info(message string, args ...any) {
	slog.Info(message, args...)
}

func Error(message string, args ...any) {
	slog.Error(message, args...)
}

func (l *ExternalLogger) Send(endpoint config.LogEndpointConfig, ctx *httpx.RequestContext, target config.TargetConfig, event Event) {
	if endpoint.Mode == "" || endpoint.Mode == config.LogOff || endpoint.URL == "" {
		return
	}
	payload := buildPayload(endpoint.Mode, ctx, target, event)
	raw, err := json.Marshal(payload)
	if err != nil {
		Error("external log marshal failed", "request_id", ctx.ID, "target", target.Name, "error", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, endpoint.URL, bytes.NewReader(raw))
	if err != nil {
		Error("external log request build failed", "request_id", ctx.ID, "target", target.Name, "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := l.client.Do(req)
	if err != nil {
		Error("external log send failed", "request_id", ctx.ID, "target", target.Name, "error", err)
		return
	}
	_ = resp.Body.Close()
}

func buildPayload(mode string, ctx *httpx.RequestContext, target config.TargetConfig, event Event) map[string]any {
	payload := map[string]any{
		"status":     event.Status,
		"route":      ctx.Route.Name,
		"target":     target.Name,
		"request_id": ctx.ID,
	}
	if event.Status == "fail" {
		payload["reason"] = event.Reason
		payload["error"] = event.Error
	}
	if mode == config.LogMessageURL || mode == config.LogFull {
		payload["target_url"] = event.TargetURL
	}
	if mode != config.LogFull {
		return payload
	}

	body := ctx.Body
	truncated := false
	if len(body) > maxFullLogBody {
		body = body[:maxFullLogBody]
		truncated = true
	}
	payload["client_ip"] = ctx.ClientIP
	payload["method"] = ctx.Method
	payload["path"] = ctx.Path
	payload["query"] = ctx.Query
	payload["headers"] = ctx.Headers
	payload["body"] = string(body)
	payload["body_truncated"] = truncated
	return payload
}
