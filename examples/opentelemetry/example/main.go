package main

import (
	"context"
	"fmt"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	"log"
	"os"
	"time"
)

func audit(ctx context.Context, provider *trace.TracerProvider) string {
	tracer := provider.Tracer("audit")
	ctx, root := tracer.Start(ctx, "audit")
	defer root.End()
	_, load := tracer.Start(ctx, "load page")
	time.Sleep(30 * time.Millisecond) // Simulated network delay.
	load.End()
	_, check := tracer.Start(ctx, "check headers")
	check.End()
	return root.SpanContext().TraceID().String()
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(os.Getenv("OTLP_ENDPOINT")))
	if err != nil {
		log.Fatal(err)
	}
	provider := trace.NewTracerProvider(trace.WithBatcher(exporter), trace.WithResource(resource.NewSchemaless(attribute.String("service.name", "audit"))))
	id := audit(ctx, provider)
	if err := provider.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("http://127.0.0.1:16686/trace/" + id)
}
