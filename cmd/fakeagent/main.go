package main

import (
	"context"
	"log"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	// Bus: carries finished passengers (spans) to the city (Jaeger) over OTLP HTTP.
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// Depot: owns the bus. WithBatcher means the bus waits for a group of passengers, then drives.
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter))
	defer tp.Shutdown(context.Background())

	// Put the depot on the city map, so every ticket booth sends passengers here.
	otel.SetTracerProvider(tp)

	skills, err := discoverSkills(".agents/skills")
	if err != nil {
		log.Fatal(err)
	}

	for i := range skills {
		if skills[i].Hash, err = hashSkill(skills[i].Dir); err != nil {
			log.Fatal(err)
		}
	}

	// The main trip starts. ctx is the ticket that says "you belong to this trip".
	ctx, run := tracer.Start(context.Background(), "invoke_agent fake-agent",
		trace.WithAttributes(
			attribute.String("gen_ai.operation.name", "invoke_agent"),
			attribute.String("gen_ai.agent.name", "fake-agent"),
		))
	defer run.End()

	var catalog []string
	for _, s := range skills {
		catalog = append(catalog, s.Name+"@"+s.Hash)
	}
	installed := installedSkills(".agents/skills")
	run.SetAttributes(
		attribute.StringSlice("skillbridge.skills.installed", installed),
		attribute.StringSlice("skillbridge.skills.catalog", catalog),
		attribute.Int("skillbridge.skills.installed_count", len(installed)),
		attribute.Int("skillbridge.skills.catalog_count", len(catalog)),
	)

	readCatalog(ctx)

	if s, ok := pickSkill(ctx, "refund", skills); ok {
		if err := loadSkill(ctx, s); err != nil {
			log.Println("load failed:", err)
		}
	}

}

// Ticket booth: gives a ticket (span) to each passenger. All tickets go to the depot on the map.
var tracer = otel.Tracer("fake-agent")

func readCatalog(ctx context.Context) {
	_, span := tracer.Start(ctx, "read_catalog")
	defer span.End()
	time.Sleep(50 * time.Millisecond) // pretend to list skill folders
}
