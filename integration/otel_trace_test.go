package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type otlpDoc struct {
	ResourceSpans []otlpResourceSpan `json:"resourceSpans"`
}

type otlpResourceSpan struct {
	Resource   otlpResource    `json:"resource"`
	ScopeSpans []otlpScopeSpan `json:"scopeSpans"`
}

type otlpResource struct {
	Attributes []otlpAttr `json:"attributes"`
}

type otlpScopeSpan struct {
	Scope otlpScope  `json:"scope"`
	Spans []otlpSpan `json:"spans"`
}

type otlpScope struct {
	Name string `json:"name"`
}

type otlpSpan struct {
	TraceID           string     `json:"traceId"`
	SpanID            string     `json:"spanId"`
	ParentSpanID      string     `json:"parentSpanId,omitempty"`
	Name              string     `json:"name"`
	StartTimeUnixNano string     `json:"startTimeUnixNano"`
	EndTimeUnixNano   string     `json:"endTimeUnixNano"`
	Attributes        []otlpAttr `json:"attributes,omitempty"`
	Status            otlpStatus `json:"status"`
}

type otlpStatus struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type otlpAttr struct {
	Key   string    `json:"key"`
	Value otlpValue `json:"value"`
}

type otlpValue struct {
	StringValue *string  `json:"stringValue,omitempty"`
	IntValue    *string  `json:"intValue,omitempty"`
	BoolValue   *bool    `json:"boolValue,omitempty"`
	DoubleValue *float64 `json:"doubleValue,omitempty"`
}

func TestOTelPlanLifecycleSpans(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() { _ = tp.Shutdown(context.WithoutCancel(t.Context())) })

	h := startHotel(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		platform.WriteJSON(w, http.StatusOK, map[string]string{"externalId": "ext-plan-1"})
	}), func(deps *platform.Dependencies) {
		deps.Tracer = tp.Tracer("hotel-twin")
	})

	createResp := h.request("a", http.MethodPost, "/api/v1/brands/a/plans", planBody, "otel-create-1", http.StatusCreated)
	created := decode[struct{ ID string }](t, createResp)
	if created.ID == "" {
		t.Fatal("expected created plan ID")
	}

	h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/"+created.ID, "", "", http.StatusOK)

	h.request("a", http.MethodPatch, "/api/v1/brands/a/plans/"+created.ID, `{"status":"paused"}`, "otel-change-1", http.StatusOK)

	spans := recorder.Ended()
	var hasHTTP, hasTx, hasSaga bool
	for _, sp := range spans {
		switch {
		case strings.HasPrefix(sp.Name(), "mtc.http "):
			hasHTTP = true
		case strings.HasPrefix(sp.Name(), "mtc.tx "):
			hasTx = true
		case strings.HasPrefix(sp.Name(), "mtc.saga."):
			hasSaga = true
		}
	}
	if !hasHTTP || !hasTx || !hasSaga {
		t.Fatalf("expected http, tx, and saga spans; got http=%v tx=%v saga=%v (%d spans)", hasHTTP, hasTx, hasSaga, len(spans))
	}

	if os.Getenv("HOTEL_CAPTURE_OTLP") != "1" {
		return
	}
	raw, err := marshalOTLP(spans)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "docs", "live-pg17-trace.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func marshalOTLP(spans []sdktrace.ReadOnlySpan) ([]byte, error) {
	out := make([]otlpSpan, 0, len(spans))
	for _, sp := range spans {
		var parent string
		if sp.Parent().IsValid() {
			parent = sp.Parent().SpanID().String()
		}
		attrs := make([]otlpAttr, 0, len(sp.Attributes()))
		for _, kv := range sp.Attributes() {
			var v otlpValue
			switch kv.Value.Type() {
			case attribute.STRING:
				s := kv.Value.AsString()
				v.StringValue = &s
			case attribute.INT64:
				s := strconv.FormatInt(kv.Value.AsInt64(), 10)
				v.IntValue = &s
			case attribute.BOOL:
				b := kv.Value.AsBool()
				v.BoolValue = &b
			case attribute.FLOAT64:
				f := kv.Value.AsFloat64()
				v.DoubleValue = &f
			default:
				s := kv.Value.AsString()
				v.StringValue = &s
			}
			attrs = append(attrs, otlpAttr{Key: string(kv.Key), Value: v})
		}
		statusCode := 0
		switch sp.Status().Code {
		case codes.Ok:
			statusCode = 1
		case codes.Error:
			statusCode = 2
		}
		out = append(out, otlpSpan{
			TraceID:           sp.SpanContext().TraceID().String(),
			SpanID:            sp.SpanContext().SpanID().String(),
			ParentSpanID:      parent,
			Name:              sp.Name(),
			StartTimeUnixNano: strconv.FormatInt(sp.StartTime().UnixNano(), 10),
			EndTimeUnixNano:   strconv.FormatInt(sp.EndTime().UnixNano(), 10),
			Attributes:        attrs,
			Status:            otlpStatus{Code: statusCode, Message: sp.Status().Description},
		})
	}
	svcName := "example.com/hotel-twin"
	doc := otlpDoc{
		ResourceSpans: []otlpResourceSpan{{
			Resource: otlpResource{
				Attributes: []otlpAttr{{Key: "service.name", Value: otlpValue{StringValue: &svcName}}},
			},
			ScopeSpans: []otlpScopeSpan{{
				Scope: otlpScope{Name: "hotel-twin"},
				Spans: out,
			}},
		}},
	}
	return json.MarshalIndent(doc, "", "  ")
}
