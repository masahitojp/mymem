# Trace mymem lifecycle calls in Go

Copy this example into a Go project that uses a revision of mymem with
`WithLifecycleObserver` (added in #105, after v0.1.0-beta.2). The observer
belongs to your application. There is no adapter package to install.

## Record a trace locally

Save the following as `lifecycle_test.go` in a test package. Adjust the
package name to match your tests. With mymem already resolved, run
`go mod tidy` and `go test -v -run '^TestLifecycleTrace$' .`.
The test uses an in-memory span recorder and needs no collector.

The [beta.2 Quickstart](quickstart.md#go) cannot run this test. For a
source build with the observer API, start in an empty directory
outside the checkout with Go 1.26. Set `repo` to the checkout's absolute path.
The four replacements below are only for the demo. Keep them out of your
application module.

```sh
repo=/absolute/path/to/mymem
export GOWORK=off
go mod init example.org/demo
go mod edit -require=github.com/masahitojp/mymem@v0.0.0
for suffix in '' /internal /internal/control /internal/generatedgo; do
    go mod edit -replace="github.com/masahitojp/mymem$suffix=$repo$suffix"
done
# Save lifecycle_test.go below in this directory before running these commands.
go mod edit -require=go.opentelemetry.io/otel@v1.47.0
go mod edit -require=go.opentelemetry.io/otel/trace@v1.47.0
go mod edit -require=go.opentelemetry.io/otel/sdk@v1.47.0
go mod tidy
go test -v -run '^TestLifecycleTrace$' .
```

```go
package example_test

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"github.com/masahitojp/mymem"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func observeLifecycle(tracer trace.Tracer) mymem.LifecycleObserver {
	var active sync.Map // event ID -> trace.Span
	return func(ctx context.Context, e mymem.LifecycleEvent) {
		switch e.Phase {
		case "begin":
			_, span := tracer.Start(ctx, "mymem."+e.Operation, trace.WithTimestamp(e.StartedAt))
			active.Store(e.ID, span)
		case "end":
			value, ok := active.LoadAndDelete(e.ID)
			if !ok {
				return
			}
			span := value.(trace.Span)
			defer span.End(trace.WithTimestamp(e.EndedAt))
			if e.SourceUUID != "" {
				span.SetAttributes(attribute.String("mymem.source_uuid", e.SourceUUID))
			}
			if e.ServerUUID != "" {
				span.SetAttributes(attribute.String("mymem.server_uuid", e.ServerUUID))
			}
			if e.HasGeneration {
				span.SetAttributes(attribute.String("mymem.generation", strconv.FormatUint(e.Generation, 10)))
			}
			if e.Outcome == "error" {
				span.SetStatus(codes.Error, e.ErrorCode)
				span.SetAttributes(attribute.String("error.type", e.ErrorCode))
			}
		}
	}
}

func TestLifecycleTrace(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	defer provider.Shutdown(context.Background())
	tracer := provider.Tracer("example")
	ctx, parent := tracer.Start(t.Context(), "fixture")
	defer parent.End()
	ctx = mymem.WithLifecycleObserver(ctx, observeLifecycle(tracer))

	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Name() != "mymem.start" ||
		!spans[0].Parent().Equal(parent.SpanContext()) {
		t.Fatalf("expected one child span for Start, got %v", spans)
	}
	for _, attr := range spans[0].Attributes() {
		if attr.Key == "mymem.server_uuid" && attr.Value.AsString() == db.ServerUUID() {
			t.Logf("mymem.start server_uuid=%s", db.ServerUUID())
			return
		}
	}
	t.Fatal("missing or incorrect server UUID")
}
```

## Use an existing tracer

Copy just `observeLifecycle` and pass your application's tracer and current
request context. Keep provider setup, exporters and shutdown in the application.

```go
ctx = mymem.WithLifecycleObserver(ctx, observeLifecycle(tracer))
```

Pass that context to each Start, Snapshot, Fork, Live and Reset call. They
produce sibling spans under the current parent. Registering the observer
replaces any outer lifecycle observer for that context. It does not change
the parent of SQL spans or instrument SQL queries.

- Pair calls by event ID, even when concurrent forks finish out of order.
  The map holds one span per outstanding call until its end event arrives.
  A blocked call can retain an entry. A collector may only show completed spans.
- The source UUID identifies the database captured by the snapshot. The
  server UUID identifies the resulting instance. Live starts at generation
  `"0"`. Reset reports its own committed generation even if another reset
  follows immediately. Read the event outcome because cancellation after
  commit can still mean success.
- Callbacks run inline. Keep span processors fast. The example uses only
  coarse error codes and avoids raw errors, credentials, DSNs and SQL.
  Keep UUIDs out of span names and metric labels.

See the [lifecycle event contract](compatibility.md#lifecycle-events).
