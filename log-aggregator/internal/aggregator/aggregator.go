package aggregator

import (
	"container/heap"
	"context"
	"errors"
	"time"

	"github.com/didisg/log-aggregator/internal/model"
)

type Publisher interface {
	Publish(ctx context.Context, ev model.LogEvent) error
}

type Config struct {
	MaxOutOfOrder time.Duration
	FlushInterval time.Duration
}

type Aggregator struct {
	cfg Config

	inCh chan model.LogEvent

	publisher Publisher
}

func New(cfg Config, publisher Publisher) (*Aggregator, error) {
	if publisher == nil {
		return nil, errors.New("publisher is required")
	}
	if cfg.MaxOutOfOrder < 0 {
		return nil, errors.New("max out-of-order must be >= 0")
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 200 * time.Millisecond
	}
	return &Aggregator{
		cfg:       cfg,
		inCh:      make(chan model.LogEvent, 1024),
		publisher: publisher,
	}, nil
}

func (a *Aggregator) Ingest(ev model.LogEvent) {
	// Non-blocking best effort. If we can't ingest, drop to avoid stalling callers.
	select {
	case a.inCh <- ev: // sending event
	default: // drops event if cannot ingest event into channel
	}
}

func (a *Aggregator) Run(ctx context.Context) error {
	h := &eventMinHeap{}
	heap.Init(h)

	var latestSeen time.Time
	ticker := time.NewTicker(a.cfg.FlushInterval)
	defer ticker.Stop()

	flush := func() {
		if latestSeen.IsZero() {
			return
		}
		cutoff := latestSeen.Add(-a.cfg.MaxOutOfOrder)
		for h.Len() > 0 {
			ev := (*h)[0]
			if ev.Timestamp.After(cutoff) {
				return
			}
			_ = heap.Pop(h).(model.LogEvent)
			_ = a.publisher.Publish(ctx, ev)
		}
	}

	for {
		select {
		case <-ctx.Done(): // context cancellation, clean up
			// Best-effort drain: if you want strict semantics, run with a graceful shutdown timeout.
			flush()
			return ctx.Err()

		case ev := <-a.inCh:
			if ev.Timestamp.After(latestSeen) {
				latestSeen = ev.Timestamp
			}
			heap.Push(h, ev)
			flush()

		case <-ticker.C:
			flush()
		}
	}
}
