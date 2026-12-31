package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestInitTracingNoopWhenUnset(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")

	shutdown, err := initTracing(context.Background(), "hotel-twin", "test")
	if err != nil {
		t.Fatalf("initTracing returned error when unset: %v", err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("noop shutdown returned error: %v", err)
	}
}

func TestInitTracingExportsToOTLPEndpoint(t *testing.T) {
	var received atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	prev := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", srv.URL+"/v1/traces")

	shutdown, err := initTracing(context.Background(), "hotel-twin", "test")
	if err != nil {
		t.Fatalf("initTracing failed: %v", err)
	}

	_, span := otel.Tracer("hotel-twin-test").Start(context.Background(), "ping")
	span.End()

	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("tracing shutdown failed: %v", err)
	}
	if received.Load() == 0 {
		t.Fatalf("expected at least one OTLP trace export request, got 0")
	}
}
