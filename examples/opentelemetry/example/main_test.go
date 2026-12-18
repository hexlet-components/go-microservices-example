package main

import (
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"testing"
)

func TestParent(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	provider := trace.NewTracerProvider(trace.WithSpanProcessor(spans))
	id := audit(t.Context(), provider)
	got := spans.Ended()
	if len(got) != 3 || got[2].Name() != "audit" {
		t.Fatal(got)
	}
	for _, child := range got[:2] {
		if child.SpanContext().TraceID().String() != id || child.Parent().SpanID() != got[2].SpanContext().SpanID() {
			t.Fatal(child.Name())
		}
	}
}
