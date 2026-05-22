package forwarder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fanout-relay/internal/config"
	"fanout-relay/internal/httpx"
	"fanout-relay/internal/logger"
	"fanout-relay/internal/modify"
	"fanout-relay/internal/router"
	relaytemplate "fanout-relay/internal/template"
	"fanout-relay/internal/validation"
)

const maxTargetResponseBytes = 1024 * 1024
const maxEventBodyPreviewBytes = 8 * 1024
const maxEventHeaderValueBytes = 512

type Relay struct {
	cfg      *config.Config
	router   *router.Router
	ip       *httpx.ClientIPResolver
	logs     *logger.ExternalLogger
	maxBytes int64
	observer Observer
}

type Observer interface {
	Active() bool
	Publish(Event)
}

type Event struct {
	RequestID     string         `json:"request_id"`
	Time          time.Time      `json:"time"`
	DurationMS    int64          `json:"duration_ms"`
	Method        string         `json:"method"`
	Path          string         `json:"path"`
	RawQuery      string         `json:"raw_query,omitempty"`
	Route         string         `json:"route,omitempty"`
	ClientIP      string         `json:"client_ip,omitempty"`
	Source        string         `json:"source"`
	Outcome       string         `json:"outcome"`
	ResponseCode  int            `json:"response_code"`
	Error         string         `json:"error,omitempty"`
	Headers       http.Header    `json:"headers,omitempty"`
	BodyPreview   string         `json:"body_preview,omitempty"`
	BodyTruncated bool           `json:"body_truncated"`
	Results       []TargetResult `json:"results,omitempty"`
}

type requestSourceKey struct{}

type TargetResult struct {
	Target     string  `json:"target"`
	URL        string  `json:"url"`
	Success    bool    `json:"success"`
	StatusCode int     `json:"status_code"`
	Error      *string `json:"error"`
	Body       []byte  `json:"-"`
}

type PreviewResult struct {
	RequestID     string            `json:"request_id"`
	Route         string            `json:"route,omitempty"`
	Method        string            `json:"method"`
	Path          string            `json:"path"`
	RawQuery      string            `json:"raw_query,omitempty"`
	Args          map[string]string `json:"args,omitempty"`
	Query         url.Values        `json:"query,omitempty"`
	Headers       http.Header       `json:"headers,omitempty"`
	BodyPreview   string            `json:"body_preview,omitempty"`
	BodyTruncated bool              `json:"body_truncated"`
	Targets       []PreviewTarget   `json:"targets,omitempty"`
	Success       bool              `json:"success"`
	Error         string            `json:"error,omitempty"`
}

type PreviewTarget struct {
	Target  string      `json:"target"`
	URL     string      `json:"url"`
	Headers http.Header `json:"headers,omitempty"`
}

type preparedTarget struct {
	URL     string
	Headers http.Header
}

func New(cfg *config.Config) (*Relay, error) {
	r, err := router.New(cfg.Routes)
	if err != nil {
		return nil, err
	}
	ip, err := httpx.NewClientIPResolver(cfg.Server.TrustedProxies)
	if err != nil {
		return nil, err
	}
	return &Relay{
		cfg:      cfg,
		router:   r,
		ip:       ip,
		logs:     logger.New(),
		maxBytes: cfg.Server.MaxBodySizeMB * 1024 * 1024,
	}, nil
}

func (r *Relay) SetObserver(observer Observer) {
	r.observer = observer
}

func WithRequestSource(ctx context.Context, source string) context.Context {
	return context.WithValue(ctx, requestSourceKey{}, source)
}

func (r *Relay) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	started := time.Now()
	requestID := httpx.NewRequestID()
	body, err := httpx.ReadLimitedBody(w, req, r.maxBytes)
	if err != nil {
		r.publishBasicEvent(req, requestID, started, nil, "body_too_large", http.StatusRequestEntityTooLarge, err.Error())
		httpx.WriteJSON(w, http.StatusRequestEntityTooLarge, httpx.ErrorResponse{RequestID: requestID, Error: "body_too_large", Message: err.Error()})
		return
	}

	clientIP, clientPort := r.ip.Resolve(req)
	match, ok := r.router.MatchPath(req.URL.Path)
	if !ok {
		r.publishBasicEvent(req, requestID, started, body, "route_not_found", http.StatusNotFound, "No route matched request")
		httpx.WriteJSON(w, http.StatusNotFound, httpx.ErrorResponse{RequestID: requestID, Error: "route_not_found", Message: "No route matched request"})
		return
	}

	ctx := &httpx.RequestContext{
		ID:         requestID,
		Method:     req.Method,
		Path:       req.URL.Path,
		RawURL:     req.URL.String(),
		RawQuery:   req.URL.RawQuery,
		Body:       body,
		ClientIP:   clientIP,
		ClientPort: clientPort,
		Route:      match.Route,
		Args:       match.Args,
		Headers:    req.Header.Clone(),
		Query:      cloneValues(req.URL.Query()),
	}

	if !router.MethodAllowed(ctx.Route, ctx.Method) {
		err := fmt.Errorf("Method %s is not allowed for route %s", ctx.Method, ctx.Route.Name)
		logger.Error("validation failed", "request_id", ctx.ID, "route", ctx.Route.Name, "error", err)
		r.logValidationFailure(ctx, err)
		r.publishContextEvent(req, started, ctx, "validation_failed", http.StatusBadRequest, err.Error(), nil)
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{RequestID: ctx.ID, Error: "validation_failed", Message: err.Error()})
		return
	}

	if err := r.validate(ctx); err != nil {
		logger.Error("validation failed", "request_id", ctx.ID, "route", ctx.Route.Name, "error", err)
		r.logValidationFailure(ctx, err)
		r.publishContextEvent(req, started, ctx, "validation_failed", http.StatusBadRequest, err.Error(), nil)
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{RequestID: ctx.ID, Error: "validation_failed", Message: err.Error()})
		return
	}

	modify.Args(ctx.Args, ctx.Route.Modify.Args, ctx)
	results := r.execute(ctx)
	r.publishContextEvent(req, started, ctx, forwardOutcome(results), responseStatus(ctx, results), firstError(results), results)
	r.respond(w, ctx, results)
}

func (r *Relay) Preview(req *http.Request) PreviewResult {
	started := time.Now()
	requestID := httpx.NewRequestID()
	body, err := readPreviewBody(req, r.maxBytes)
	if err != nil {
		r.publishBasicEvent(req, requestID, started, nil, "body_too_large", http.StatusRequestEntityTooLarge, err.Error())
		return PreviewResult{RequestID: requestID, Method: req.Method, Path: req.URL.Path, RawQuery: req.URL.RawQuery, Error: err.Error()}
	}

	clientIP, clientPort := r.ip.Resolve(req)
	match, ok := r.router.MatchPath(req.URL.Path)
	if !ok {
		message := "No route matched request"
		r.publishBasicEvent(req, requestID, started, body, "route_not_found", http.StatusNotFound, message)
		bodyPreview, bodyTruncated := bodyPreview(body)
		return PreviewResult{RequestID: requestID, Method: req.Method, Path: req.URL.Path, RawQuery: req.URL.RawQuery, BodyPreview: bodyPreview, BodyTruncated: bodyTruncated, Error: message}
	}

	ctx := &httpx.RequestContext{
		ID:         requestID,
		Method:     req.Method,
		Path:       req.URL.Path,
		RawURL:     req.URL.String(),
		RawQuery:   req.URL.RawQuery,
		Body:       body,
		ClientIP:   clientIP,
		ClientPort: clientPort,
		Route:      match.Route,
		Args:       match.Args,
		Headers:    req.Header.Clone(),
		Query:      cloneValues(req.URL.Query()),
	}

	bodyPreview, bodyTruncated := bodyPreview(body)
	result := PreviewResult{
		RequestID:     ctx.ID,
		Route:         ctx.Route.Name,
		Method:        ctx.Method,
		Path:          ctx.Path,
		RawQuery:      ctx.RawQuery,
		Args:          ctx.Args,
		Query:         ctx.Query,
		Headers:       limitedHeaders(ctx.Headers),
		BodyPreview:   bodyPreview,
		BodyTruncated: bodyTruncated,
	}

	if !router.MethodAllowed(ctx.Route, ctx.Method) {
		err := fmt.Errorf("Method %s is not allowed for route %s", ctx.Method, ctx.Route.Name)
		result.Error = err.Error()
		r.publishContextEvent(req, started, ctx, "validation_failed", http.StatusBadRequest, err.Error(), nil)
		return result
	}
	if err := r.validate(ctx); err != nil {
		result.Error = err.Error()
		r.publishContextEvent(req, started, ctx, "validation_failed", http.StatusBadRequest, err.Error(), nil)
		return result
	}

	modify.Args(ctx.Args, ctx.Route.Modify.Args, ctx)
	result.Args = ctx.Args
	targets := make([]PreviewTarget, 0, len(ctx.Route.Targets))
	for _, target := range ctx.Route.Targets {
		prepared, err := r.prepareTarget(ctx, target)
		if err != nil {
			result.Error = err.Error()
			r.publishContextEvent(req, started, ctx, "dry_run_failed", http.StatusBadRequest, err.Error(), nil)
			return result
		}
		targets = append(targets, PreviewTarget{
			Target:  target.Name,
			URL:     prepared.URL,
			Headers: limitedHeaders(prepared.Headers),
		})
	}
	result.Targets = targets
	result.Success = true
	r.publishContextEvent(req, started, ctx, "dry_run_ok", http.StatusOK, "", nil)
	return result
}

func (r *Relay) validate(ctx *httpx.RequestContext) error {
	if err := validation.IP(ctx.ClientIP, ctx.Route.Validations.IPs); err != nil {
		return err
	}
	if err := validation.Args(ctx.Args, ctx.Route.Validations.Args); err != nil {
		return err
	}
	if err := validation.Headers(ctx.Headers, ctx.Route.Validations.Headers); err != nil {
		return err
	}
	if err := validation.Queries(ctx.Query, ctx.Route.Validations.Queries); err != nil {
		return err
	}
	return nil
}

func (r *Relay) execute(ctx *httpx.RequestContext) []TargetResult {
	switch ctx.Route.Response.Mode {
	case config.ResponseFirstSuccess:
		for _, target := range ctx.Route.Targets {
			result := r.forwardOne(ctx, target)
			if result.Success {
				return []TargetResult{result}
			}
			if len(ctx.Route.Targets) == 1 {
				return []TargetResult{result}
			}
			if target.Name == ctx.Route.Targets[len(ctx.Route.Targets)-1].Name {
				return []TargetResult{result}
			}
		}
		return nil
	default:
		results := make([]TargetResult, 0, len(ctx.Route.Targets))
		for _, target := range ctx.Route.Targets {
			results = append(results, r.forwardOne(ctx, target))
		}
		return results
	}
}

func (r *Relay) forwardOne(ctx *httpx.RequestContext, target config.TargetConfig) TargetResult {
	prepared, err := r.prepareTarget(ctx, target)
	if err != nil {
		return r.failResult(ctx, target, "", 0, err.Error(), "forward_failed")
	}

	outReq, err := http.NewRequest(ctx.Method, prepared.URL, bytes.NewReader(ctx.Body))
	if err != nil {
		return r.failResult(ctx, target, prepared.URL, 0, "build target request: "+err.Error(), "forward_failed")
	}
	outReq.Header = prepared.Headers

	client := &http.Client{Timeout: time.Duration(target.TimeoutSeconds) * time.Second}
	resp, err := client.Do(outReq)
	if err != nil {
		return r.failResult(ctx, target, prepared.URL, 0, err.Error(), "forward_failed")
	}
	defer resp.Body.Close()

	responseBody, readErr := io.ReadAll(io.LimitReader(resp.Body, maxTargetResponseBytes+1))
	if readErr != nil {
		return r.failResult(ctx, target, prepared.URL, resp.StatusCode, "read target response: "+readErr.Error(), "forward_failed")
	}
	if len(responseBody) > maxTargetResponseBytes {
		responseBody = responseBody[:maxTargetResponseBytes]
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return r.failResult(ctx, target, prepared.URL, resp.StatusCode, "target returned non-2xx status", "target_status_failed", responseBody)
	}

	result := TargetResult{Target: target.Name, URL: prepared.URL, Success: true, StatusCode: resp.StatusCode, Body: responseBody}
	logger.Info("target success", "request_id", ctx.ID, "route", ctx.Route.Name, "target", target.Name, "status_code", resp.StatusCode)
	r.logs.Send(target.Logs.Success, ctx, target, logger.Event{Status: "success", TargetURL: prepared.URL, StatusCode: resp.StatusCode})
	return result
}

func (r *Relay) prepareTarget(ctx *httpx.RequestContext, target config.TargetConfig) (preparedTarget, error) {
	targetURL := relaytemplate.RenderTargetURL(target.URL, ctx, &target)
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return preparedTarget{}, fmt.Errorf("invalid target url: %w", err)
	}
	query := parsed.Query()
	for key, values := range ctx.Query {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	tmpCtx := *ctx
	tmpCtx.Query = query
	modify.Queries(query, ctx.Route.Modify.Queries, &tmpCtx)
	parsed.RawQuery = query.Encode()
	targetURL = parsed.String()

	headers := httpx.CloneHeadersWithoutHopByHop(ctx.Headers)
	httpx.AddForwardedHeaders(headers, ctx.ClientIP)
	headerCtx := *ctx
	headerCtx.Query = query
	headerCtx.Headers = headers
	modify.Headers(headers, ctx.Route.Modify.Headers, &headerCtx)

	return preparedTarget{URL: targetURL, Headers: headers}, nil
}

func (r *Relay) failResult(ctx *httpx.RequestContext, target config.TargetConfig, targetURL string, statusCode int, message string, reason string, body ...[]byte) TargetResult {
	errText := message
	result := TargetResult{Target: target.Name, URL: targetURL, Success: false, StatusCode: statusCode, Error: &errText}
	if len(body) > 0 {
		result.Body = body[0]
	}
	logger.Error("target failed", "request_id", ctx.ID, "route", ctx.Route.Name, "target", target.Name, "reason", reason, "error", message, "status_code", statusCode)
	r.logs.Send(target.Logs.Fail, ctx, target, logger.Event{Status: "fail", Reason: reason, Error: message, TargetURL: targetURL, StatusCode: statusCode})
	return result
}

func (r *Relay) logValidationFailure(ctx *httpx.RequestContext, err error) {
	for _, target := range ctx.Route.Targets {
		r.logs.Send(target.Logs.Fail, ctx, target, logger.Event{Status: "fail", Reason: "validation_failed", Error: err.Error()})
	}
}

func (r *Relay) respond(w http.ResponseWriter, ctx *httpx.RequestContext, results []TargetResult) {
	switch ctx.Route.Response.Mode {
	case config.ResponseAggregate:
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"request_id": ctx.ID,
			"route":      ctx.Route.Name,
			"results":    results,
		})
	case config.ResponseAlways200:
		httpx.WriteJSON(w, ctx.Route.Response.SuccessStatus, map[string]any{"request_id": ctx.ID, "status": "ok"})
	case config.ResponseAllSuccess:
		if allSuccessful(results) {
			httpx.WriteJSON(w, ctx.Route.Response.SuccessStatus, map[string]any{"request_id": ctx.ID, "status": "success"})
			return
		}
		httpx.WriteJSON(w, ctx.Route.Response.FailStatus, httpx.ErrorResponse{RequestID: ctx.ID, Error: "forward_failed", Message: "At least one target failed"})
	default:
		for _, result := range results {
			if result.Success {
				w.WriteHeader(result.StatusCode)
				_, _ = w.Write(result.Body)
				return
			}
		}
		httpx.WriteJSON(w, ctx.Route.Response.FailStatus, httpx.ErrorResponse{RequestID: ctx.ID, Error: "forward_failed", Message: firstError(results)})
	}
}

func allSuccessful(results []TargetResult) bool {
	if len(results) == 0 {
		return false
	}
	for _, result := range results {
		if !result.Success {
			return false
		}
	}
	return true
}

func firstError(results []TargetResult) string {
	for _, result := range results {
		if result.Error != nil {
			return *result.Error
		}
	}
	return "All targets failed"
}

func forwardOutcome(results []TargetResult) string {
	if allSuccessful(results) {
		return "success"
	}
	return "forward_failed"
}

func responseStatus(ctx *httpx.RequestContext, results []TargetResult) int {
	switch ctx.Route.Response.Mode {
	case config.ResponseAggregate:
		return http.StatusOK
	case config.ResponseAlways200:
		return ctx.Route.Response.SuccessStatus
	case config.ResponseAllSuccess:
		if allSuccessful(results) {
			return ctx.Route.Response.SuccessStatus
		}
		return ctx.Route.Response.FailStatus
	default:
		for _, result := range results {
			if result.Success {
				return result.StatusCode
			}
		}
		return ctx.Route.Response.FailStatus
	}
}

func (r *Relay) observerActive() bool {
	return r.observer != nil && r.observer.Active()
}

func (r *Relay) publishBasicEvent(req *http.Request, requestID string, started time.Time, body []byte, outcome string, status int, message string) {
	if !r.observerActive() {
		return
	}
	bodyPreview, bodyTruncated := bodyPreview(body)
	r.observer.Publish(Event{
		RequestID:     requestID,
		Time:          started.UTC(),
		DurationMS:    time.Since(started).Milliseconds(),
		Method:        req.Method,
		Path:          req.URL.Path,
		RawQuery:      req.URL.RawQuery,
		Source:        requestSource(req),
		Outcome:       outcome,
		ResponseCode:  status,
		Error:         message,
		Headers:       limitedHeaders(req.Header),
		BodyPreview:   bodyPreview,
		BodyTruncated: bodyTruncated,
	})
}

func (r *Relay) publishContextEvent(req *http.Request, started time.Time, ctx *httpx.RequestContext, outcome string, status int, message string, results []TargetResult) {
	if !r.observerActive() {
		return
	}
	bodyPreview, bodyTruncated := bodyPreview(ctx.Body)
	event := Event{
		RequestID:     ctx.ID,
		Time:          started.UTC(),
		DurationMS:    time.Since(started).Milliseconds(),
		Method:        ctx.Method,
		Path:          ctx.Path,
		RawQuery:      ctx.RawQuery,
		Route:         ctx.Route.Name,
		ClientIP:      ctx.ClientIP,
		Source:        requestSource(req),
		Outcome:       outcome,
		ResponseCode:  status,
		Headers:       limitedHeaders(ctx.Headers),
		BodyPreview:   bodyPreview,
		BodyTruncated: bodyTruncated,
		Results:       results,
	}
	if outcome != "success" {
		event.Error = message
	}
	r.observer.Publish(event)
}

func requestSource(req *http.Request) string {
	source, ok := req.Context().Value(requestSourceKey{}).(string)
	if !ok || strings.TrimSpace(source) == "" {
		return "external"
	}
	return source
}

func bodyPreview(body []byte) (string, bool) {
	if len(body) <= maxEventBodyPreviewBytes {
		return string(body), false
	}
	return string(body[:maxEventBodyPreviewBytes]), true
}

func readPreviewBody(req *http.Request, maxBytes int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(req.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("read body: request body too large")
	}
	return body, nil
}

func limitedHeaders(headers http.Header) http.Header {
	cloned := http.Header{}
	for name, values := range headers {
		for _, value := range values {
			if len(value) > maxEventHeaderValueBytes {
				value = value[:maxEventHeaderValueBytes] + "...[truncated]"
			}
			cloned.Add(name, value)
		}
	}
	return cloned
}

func cloneValues(values url.Values) url.Values {
	cloned := url.Values{}
	for key, items := range values {
		for _, item := range items {
			cloned.Add(key, item)
		}
	}
	return cloned
}

func MarshalAggregate(results []TargetResult) ([]byte, error) {
	return json.Marshal(results)
}

func ResultError(err string) *string {
	return &err
}

func (r TargetResult) String() string {
	if r.Error != nil {
		return fmt.Sprintf("%s %s %d %s", r.Target, r.URL, r.StatusCode, *r.Error)
	}
	return fmt.Sprintf("%s %s %d", r.Target, r.URL, r.StatusCode)
}
