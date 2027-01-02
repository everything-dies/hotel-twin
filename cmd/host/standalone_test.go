package main

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

func TestIsStandalone(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want bool
	}{
		{"", false},
		{"false", false},
		{"0", false},
		{"true", true},
		{"TRUE", true},
		{"1", true},
		{"yes", true},
	} {
		t.Setenv("HOTEL_TWIN_STANDALONE", tc.val)
		if got := isStandalone(); got != tc.want {
			t.Errorf("isStandalone(%q) = %v, want %v", tc.val, got, tc.want)
		}
	}
}

func TestStandaloneLoopbackAndDefaults(t *testing.T) {
	ctx := context.Background()
	signer, err := newStandaloneSigner()
	if err != nil {
		t.Fatalf("newStandaloneSigner failed: %v", err)
	}
	baseURL, shutdown, err := startStandaloneLoopback(ctx, signer)
	if err != nil {
		t.Fatalf("startStandaloneLoopback failed: %v", err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })

	client := &http.Client{}
	for _, tc := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/.well-known/jwks.json", http.StatusOK},
		{http.MethodPost, "/oauth/token", http.StatusOK},
		{http.MethodPost, "/events", http.StatusAccepted},
	} {
		req, reqErr := http.NewRequestWithContext(ctx, tc.method, baseURL+tc.path, nil)
		if reqErr != nil {
			t.Fatalf("build request %s %s: %v", tc.method, tc.path, reqErr)
		}
		resp, doErr := client.Do(req)
		if doErr != nil {
			t.Fatalf("request %s %s: %v", tc.method, tc.path, doErr)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Errorf("%s %s status = %d, want %d", tc.method, tc.path, resp.StatusCode, tc.status)
		}
	}

	// Preserve an explicitly configured env var while filling unset defaults.
	t.Setenv("SC_HOST_NAME", "custom-demo")
	t.Setenv("SC_PARTNERS", "")
	t.Setenv("SC_INTERVALS", "")
	if defErr := applyStandaloneDefaults(baseURL); defErr != nil {
		t.Fatalf("applyStandaloneDefaults failed: %v", defErr)
	}
	if got := os.Getenv("SC_HOST_NAME"); got != "custom-demo" {
		t.Errorf("SC_HOST_NAME = %q, want custom-demo", got)
	}
	if got := os.Getenv("SC_PARTNERS"); got != "{}" {
		t.Errorf("SC_PARTNERS = %q, want {}", got)
	}
	if got := os.Getenv("SC_INTERVALS"); got == "" {
		t.Errorf("SC_INTERVALS was not populated")
	}

	// Exercise standalone queue and sink stubs cleanly.
	var q standaloneQueue
	exists, existsErr := q.Exists(ctx, "allotment.completed")
	if existsErr != nil || !exists {
		t.Fatalf("standaloneQueue.Exists = (%v, %v), want (true, nil)", exists, existsErr)
	}
	if pubErr := q.Publish(ctx, "t", platform.Message{ID: "m1"}); pubErr != nil {
		t.Fatalf("standaloneQueue.Publish: %v", pubErr)
	}
	if dlqErr := q.DeadLetter(ctx, platform.Message{ID: "m1"}, "test"); dlqErr != nil {
		t.Fatalf("standaloneQueue.DeadLetter: %v", dlqErr)
	}
	runCtx, cancel := context.WithCancel(ctx)
	cancel()
	if runErr := q.Run(runCtx, nil); runErr != nil {
		t.Fatalf("standaloneQueue.Run: %v", runErr)
	}
	if closeErr := q.Close(ctx); closeErr != nil {
		t.Fatalf("standaloneQueue.Close: %v", closeErr)
	}

	s := standaloneSink{kind: "broker", topic: "forecast-events"}
	if sendErr := s.Send(ctx, platform.Outbound{ID: "e1"}, platform.Delivery{}); sendErr != nil {
		t.Fatalf("standaloneSink.Send: %v", sendErr)
	}
}
