package demos

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

// GoroutinesAndWaitGroup shows the basic "spawn N goroutines and wait" pattern.
func GoroutinesAndWaitGroup(ctx context.Context, logger *log.Logger) error {
	const n = 5

	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		id := i
		go func() {
			defer wg.Done()

			// Always consider a cancellation path in goroutines that might block or run long.
			select {
			case <-ctx.Done():
				logger.Printf("[g%d] cancelled before starting: %v", id, ctx.Err())
				return
			default:
			}

			// Simulate work.
			d := time.Duration(50+rand.Intn(100)) * time.Millisecond
			time.Sleep(d)
			logger.Printf("[g%d] finished work in %s", id, d)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("waitgroup demo timed out: %w", ctx.Err())
	case <-done:
		logger.Printf("all %d goroutines completed", n)
		return nil
	}
}

