package demos

import (
	"context"
	"fmt"
	"log"
	"time"
)

// SelectPatterns demonstrates select for multiplexing, timeouts, and non-blocking operations.
func SelectPatterns(ctx context.Context, logger *log.Logger) error {
	if err := selectMultiplex(ctx, logger); err != nil {
		return err
	}
	return selectNonBlocking(ctx, logger)
}

func selectMultiplex(ctx context.Context, logger *log.Logger) error {
	logger.Printf("select multiplex + timeout: wait for whichever channel is ready")

	a := make(chan string, 1)
	b := make(chan string, 1)

	go func() {
		time.Sleep(40 * time.Millisecond)
		a <- "A"
	}()
	go func() {
		time.Sleep(70 * time.Millisecond)
		b <- "B"
	}()

	got := 0
	for got < 2 {
		select {
		case <-ctx.Done():
			return fmt.Errorf("select multiplex cancelled: %w", ctx.Err())
		case v := <-a:
			logger.Printf("  got from a: %s", v)
			got++
		case v := <-b:
			logger.Printf("  got from b: %s", v)
			got++
		case <-time.After(100 * time.Millisecond):
			// time.After is handy for simple timeouts; for loops/high-frequency use, prefer a reusable time.Timer.
			return fmt.Errorf("select multiplex timeout waiting for messages")
		}
	}
	return nil
}

func selectNonBlocking(ctx context.Context, logger *log.Logger) error {
	logger.Printf("select + default: non-blocking send/receive")

	ch := make(chan int, 1)

	// Non-blocking send
	select {
	case <-ctx.Done():
		return ctx.Err()
	case ch <- 1:
		logger.Printf("  sent 1")
	default:
		logger.Printf("  send would block")
	}

	// Non-blocking receive
	select {
	case <-ctx.Done():
		return ctx.Err()
	case v := <-ch:
		logger.Printf("  received %d", v)
	default:
		logger.Printf("  receive would block")
	}

	// Now channel is empty, non-blocking receive will hit default.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case v := <-ch:
		logger.Printf("  received %d", v)
	default:
		logger.Printf("  channel empty; moving on without blocking")
	}

	return nil
}

