package forwarder

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"fanout-relay/internal/config"
)

type testObserver struct {
	events []Event
}

func (o *testObserver) Active() bool {
	return true
}

func (o *testObserver) Publish(event Event) {
	o.events = append(o.events, event)
}

func TestObserverPublishesSuccess(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))
	defer target.Close()

	relay := newTestRelay(t, target.URL, []string{http.MethodPost})
	observer := &testObserver{}
	relay.SetObserver(observer)

	req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader("hello"))
	relay.ServeHTTP(httptest.NewRecorder(), req)

	if len(observer.events) != 1 {
		t.Fatalf("expected one event, got %d", len(observer.events))
	}
	event := observer.events[0]
	if event.Outcome != "success" || event.ResponseCode != http.StatusCreated {
		t.Fatalf("unexpected event: %+v", event)
	}
	if event.BodyPreview != "hello" {
		t.Fatalf("unexpected body preview: %q", event.BodyPreview)
	}
}

func TestObserverPublishesValidationFailure(t *testing.T) {
	relay := newTestRelay(t, "https://example.com/hook", []string{http.MethodPost})
	observer := &testObserver{}
	relay.SetObserver(observer)

	relay.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/hook", nil))

	if len(observer.events) != 1 {
		t.Fatalf("expected one event, got %d", len(observer.events))
	}
	event := observer.events[0]
	if event.Outcome != "validation_failed" || event.ResponseCode != http.StatusBadRequest {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestObserverPublishesTargetFailure(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Error(w, "bad", http.StatusInternalServerError)
	}))
	defer target.Close()

	relay := newTestRelay(t, target.URL, []string{http.MethodPost})
	observer := &testObserver{}
	relay.SetObserver(observer)

	relay.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/hook", nil))

	if len(observer.events) != 1 {
		t.Fatalf("expected one event, got %d", len(observer.events))
	}
	event := observer.events[0]
	if event.Outcome != "forward_failed" || event.ResponseCode != http.StatusBadGateway {
		t.Fatalf("unexpected event: %+v", event)
	}
}

func TestPreviewDoesNotSendToTarget(t *testing.T) {
	var hits int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()

	relay := newTestRelay(t, target.URL, []string{http.MethodPost})
	observer := &testObserver{}
	relay.SetObserver(observer)

	req := httptest.NewRequest(http.MethodPost, "/hook?token=abc", strings.NewReader("preview"))
	req = req.WithContext(WithRequestSource(req.Context(), "ui_dry_run"))
	preview := relay.Preview(req)

	if !preview.Success {
		t.Fatalf("expected preview success, got %+v", preview)
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatal("preview must not send request to target")
	}
	if len(preview.Targets) != 1 || !strings.Contains(preview.Targets[0].URL, "token=abc") {
		t.Fatalf("expected rendered target preview, got %+v", preview.Targets)
	}
	if len(observer.events) != 1 || observer.events[0].Outcome != "dry_run_ok" || observer.events[0].Source != "ui_dry_run" {
		t.Fatalf("unexpected preview event: %+v", observer.events)
	}
}

func TestPreviewPublishesValidationFailure(t *testing.T) {
	relay := newTestRelay(t, "https://example.com/hook", []string{http.MethodPost})
	observer := &testObserver{}
	relay.SetObserver(observer)

	req := httptest.NewRequest(http.MethodGet, "/hook", nil)
	req = req.WithContext(WithRequestSource(req.Context(), "ui_dry_run"))
	preview := relay.Preview(req)

	if preview.Success || preview.Error == "" {
		t.Fatalf("expected preview validation error, got %+v", preview)
	}
	if len(observer.events) != 1 || observer.events[0].Outcome != "validation_failed" {
		t.Fatalf("unexpected preview event: %+v", observer.events)
	}
}

func newTestRelay(t *testing.T, targetURL string, methods []string) *Relay {
	t.Helper()
	cfg := &config.Config{
		Server: config.ServerConfig{Listen: ":8080"},
		Routes: []config.RouteConfig{{
			Name:    "service",
			Enabled: true,
			Path:    "/hook",
			Methods: methods,
			Targets: []config.TargetConfig{{Name: "target", URL: targetURL}},
		}},
	}
	config.ApplyDefaults(cfg)
	if err := config.Validate(cfg); err != nil {
		t.Fatal(err)
	}
	relay, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return relay
}
