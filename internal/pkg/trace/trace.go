// Package trace reads OpenTelemetry trace context (used with Kratos tracing middleware).
package trace

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// IDFromContext returns the W3C trace id from the active span, or empty if none.
func IDFromContext(ctx context.Context) string {
	sc := trace.SpanFromContext(ctx).SpanContext()
	if !sc.HasTraceID() {
		return ""
	}
	return sc.TraceID().String()
}

// SpanIDFromContext returns the active span id, or empty if none.
func SpanIDFromContext(ctx context.Context) string {
	sc := trace.SpanFromContext(ctx).SpanContext()
	if !sc.HasSpanID() {
		return ""
	}
	return sc.SpanID().String()
}
