package demos

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"time"
)

// GoroutineLeaks explains common leak causes and demonstrates a safe pattern to prevent leaks.
// If unsafeLeak is true, it also starts an intentionally-leaky goroutine (for learning).
func GoroutineLeaks(ctx context.Context, logger *log.Logger, unsafeLeak bool) error {
	before := runtime.NumGoroutine()
	logger.Printf("goroutines before: %d", before)

	logger.Printf("common leak causes:")
	logger.Printf("  - goroutine blocked forever on send/receive (no receiver/sender)")
	logger.Printf("  - goroutine ranging a channel that is never closed")
	logger.Printf("  - missing cancellation path (no ctx.Done(), no done channel)")
	logger.Printf("  - time.Ticker not stopped, timers not cleaned up in long-lived loops")

	// Safe example: goroutine has a shutdown path via ctx.Done().
	safeCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
	defer cancel()

	ch := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-safeCtx.Done():
				return
			case v := <-ch:
				_ = v
			}
		}
	}()

	// Send a couple of values, then cancel.
	for i := 0; i < 2; i++ {
		select {
		case <-safeCtx.Done():
			break
		case ch <- i:
		}
	}
	<-done
	logger.Printf("safe goroutine exited via context cancellation")

	// Optional: intentionally leaky goroutine (has no shutdown path).
	if unsafeLeak {
		logger.Printf("starting intentionally-leaky goroutine (no shutdown path)...")
		leaky := make(chan struct{})
		go func() {
			// This blocks forever: nobody closes or sends to leaky.
			<-leaky
		}()
		logger.Printf("leaky goroutine started (it will live until process exit)")
	} else {
		logger.Printf("tip: run with -unsafe-leak to start an intentionally-leaky goroutine for demonstration")
	}

	// Small pause so NumGoroutine has a chance to reflect changes.
	time.Sleep(20 * time.Millisecond)
	after := runtime.NumGoroutine()
	logger.Printf("goroutines after: %d", after)

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("leaks demo cancelled: %w", err)
	}
	return nil
}

