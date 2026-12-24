package main

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestPickSkillSpan(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))

	skills := []Skill{{Name: "refunds", Description: "Handle a Refund"}}
	if s, ok := pickSkill(context.Background(), "refund", skills); !ok || s.Name != "refunds" {
		t.Fatalf("got %v, %v", s, ok)
	}
	if _, ok := pickSkill(context.Background(), "invoice", skills); ok {
		t.Fatal("expected no match")
	}

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d ended spans, want 2", len(spans))
	}
	want := attribute.String("gen_ai.tool.call.arguments", `{"task":"refund"}`)
	for _, a := range spans[0].Attributes() {
		if a == want {
			return
		}
	}
	t.Fatalf("missing %v in %v", want, spans[0].Attributes())
}
