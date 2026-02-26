package demos

import (
	"context"
	"io"
	"log"
	"testing"
	"time"
)

func TestAllDemosComplete(t *testing.T) {
	logger := log.New(io.Discard, "", 0)

	tests := []struct {
		name string
		fn   func(context.Context, *log.Logger) error
	}{
		{"goroutines_waitgroup", GoroutinesAndWaitGroup},
		{"channels", ChannelsBufferedAndUnbuffered},
		{"select", SelectPatterns},
		{"workerpool", WorkerPool},
		{"context_cancel", ContextCancellation},
		{"mutexes", MutexVsRWMutex},
		{"fan", FanOutFanIn},
		{"leaks_safe", func(ctx context.Context, l *log.Logger) error { return GoroutineLeaks(ctx, l, false) }},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := tt.fn(ctx, logger); err != nil {
				t.Fatalf("demo failed: %v", err)
			}
		})
	}
}

