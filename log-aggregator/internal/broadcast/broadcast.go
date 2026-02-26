package broadcast

import (
	"context"
	"sync"

	"github.com/didisg/log-aggregator/internal/model"
)

type Broadcaster struct {
	mu sync.RWMutex

	nextID int
	subs   map[int]chan model.LogEvent

	bufSize int
}

func New(bufSize int) *Broadcaster {
	if bufSize <= 0 {
		bufSize = 256
	}
	return &Broadcaster{
		subs:    make(map[int]chan model.LogEvent), // map to hold channels
		bufSize: bufSize,
	}
}

func (b *Broadcaster) Subscribe(ctx context.Context) <-chan model.LogEvent {
	ch := make(chan model.LogEvent, b.bufSize) // buffered with 256 buf size

	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.subs[id] = ch // register subscriber
	b.mu.Unlock()
	// clean up on ctx cancel: unregister and close channel
	go func() {
		<-ctx.Done()
		b.mu.Lock()
		if c, ok := b.subs[id]; ok {
			delete(b.subs, id)
			close(c)
		}
		b.mu.Unlock()
	}()

	return ch
}

func (b *Broadcaster) Publish(_ context.Context, ev model.LogEvent) error {
	// Best effort: drop for slow consumers.
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subs {
		select {
		case ch <- ev: // channel can proceed immediately, since it has buffer space/ receiever is ready
		default: // subscriber queue is full, nothing is done, event is not enqueued, event is dropped
		}
	}
	return nil
}
