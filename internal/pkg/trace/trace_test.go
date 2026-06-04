package trace

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func TestIDFromContext_withSpan(t *testing.T) {
	tp := sdktrace.NewTracerProvider()
	defer func() { _ = tp.Shutdown(context.Background()) }()
	otel.SetTracerProvider(tp)

	tr := tp.Tracer("test")
	ctx, span := tr.Start(context.Background(), "op")
	defer span.End()

	if IDFromContext(ctx) == "" {
		t.Fatal("expected trace id")
	}
	if SpanIDFromContext(ctx) == "" {
		t.Fatal("expected span id")
	}
}

func TestIDFromContext_empty(t *testing.T) {
	if got := IDFromContext(context.Background()); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

// Ensure trace package uses otel trace types.
var _ = trace.SpanFromContext
