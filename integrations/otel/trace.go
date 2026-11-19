package coursetrace

import (
	"context"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func Nested(ctx context.Context) (tracetest.SpanStubs, error) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()), sdktrace.WithSyncer(exporter))
	tracer := provider.Tracer("ai-course")
	ctx, parent := tracer.Start(ctx, "review")
	_, child := tracer.Start(ctx, "retrieval")
	child.End()
	parent.End()
	spans := exporter.GetSpans()
	err := provider.Shutdown(ctx)
	return spans, err
}
