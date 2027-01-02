package mymem

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

// LifecycleEvent describes one boundary of a public lifecycle call.
// Operation is start, snapshot, fork, live or reset. ID pairs begin and end
// within this process. SourceUUID identifies the database used for capture,
// including when a snapshot is later used for a fork or a Live generation.
type LifecycleEvent struct {
	ID         uint64
	Operation  string
	Phase      string
	SourceUUID string
	StartedAt  time.Time

	// End only. Outcome is "ok" or "error". ErrorCode never includes raw errors.
	EndedAt       time.Time
	Duration      time.Duration
	Outcome       string
	ErrorCode     string
	ServerUUID    string
	Generation    uint64
	HasGeneration bool
}

// LifecycleObserver runs inline and may be invoked concurrently. Return promptly.
// Status reads are safe. Do not mutate the lifecycle from a callback.
type LifecycleObserver func(context.Context, LifecycleEvent)

type observerKey struct{}

var lifecycleSequence atomic.Uint64

// WithLifecycleObserver scopes notifications to calls made with the returned
// context. Pass nil to mask an outer observer. The callback receives a context
// with the observer masked, preserving the caller's trace and cancellation.
func WithLifecycleObserver(ctx context.Context, observer LifecycleObserver) context.Context {
	return context.WithValue(ctx, observerKey{}, observer)
}

type observation struct {
	ctx      context.Context
	observer LifecycleObserver
	event    LifecycleEvent
}

func beginLifecycle(ctx context.Context, operation, source string) *observation {
	observer, _ := ctx.Value(observerKey{}).(LifecycleObserver)
	if observer == nil {
		return nil
	}
	o := &observation{WithLifecycleObserver(ctx, nil), observer, LifecycleEvent{
		ID: lifecycleSequence.Add(1), Operation: operation, Phase: "begin", SourceUUID: source, StartedAt: time.Now(),
	}}
	o.notify()
	return o
}

func (o *observation) notify() {
	// A panic in the observer must not strand a newly acquired resource.
	defer func() { _ = recover() }()
	o.observer(o.ctx, o.event)
}

func (o *observation) end(err error, db *Database, id LiveIdentity) {
	if o == nil {
		return
	}
	e := &o.event
	e.EndedAt = time.Now()
	e.Duration = e.EndedAt.Sub(e.StartedAt)
	e.Phase = "end"
	e.Outcome = "ok"
	if err != nil {
		e.Outcome = "error"
		e.ErrorCode = lifecycleError(err)
	} else if db != nil {
		e.ServerUUID = db.ServerUUID()
	} else if id.State == "ready" {
		e.ServerUUID = id.ServerUUID
		e.Generation = id.Generation
		e.HasGeneration = true
	}
	o.notify()
}

func lifecycleError(err error) string {
	var host *HostError
	if errors.As(err, &host) {
		switch host.Code {
		case "unusable", "busy", "capacity", "closed", "transaction_active", "invalid_options", "unsupported":
			return host.Code
		}
	}
	switch {
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), host != nil && host.Code == "timeout":
		return "timeout"
	case errors.Is(err, ErrBusy):
		return "busy"
	case errors.Is(err, ErrClosed):
		return "closed"
	default:
		return "other"
	}
}
