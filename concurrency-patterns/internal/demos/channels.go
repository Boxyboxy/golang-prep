package demos

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ChannelsBufferedAndUnbuffered demonstrates unbuffered vs buffered channels.
func ChannelsBufferedAndUnbuffered(ctx context.Context, logger *log.Logger) error {
	if err := unbufferedChannel(ctx, logger); err != nil {
		return err
	}
	return bufferedChannel(ctx, logger)
}

func unbufferedChannel(ctx context.Context, logger *log.Logger) error {
	logger.Printf("unbuffered channel: send blocks until a receiver is ready")

	ch := make(chan int) // unbuffered
	done := make(chan struct{})

	go func() {
		defer close(done)
		for v := range ch {
			logger.Printf("  receiver got: %d", v)
			time.Sleep(30 * time.Millisecond) // slow receiver to highlight sync behavior
		}
		logger.Printf("  receiver: channel closed")
	}()

	for i := 1; i <= 3; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("unbuffered demo cancelled: %w", ctx.Err())
		case ch <- i:
			logger.Printf("  sender sent: %d", i)
		}
	}

	close(ch) // sender closes (the side that sends)

	select {
	case <-ctx.Done():
		return fmt.Errorf("unbuffered demo cancelled waiting for receiver: %w", ctx.Err())
	case <-done:
		return nil
	}
}

func bufferedChannel(ctx context.Context, logger *log.Logger) error {
	logger.Printf("buffered channel: sends can proceed up to cap(ch) without a receiver")

	ch := make(chan int, 2) // buffered with capacity 2

	// Fill the buffer quickly.
	for i := 1; i <= 2; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("buffered demo cancelled: %w", ctx.Err())
		case ch <- i:
			logger.Printf("  sender sent: %d (len=%d cap=%d)", i, len(ch), cap(ch))
		}
	}

	// The next send would block until something receives. We'll receive one element first.
	select {
	case <-ctx.Done():
		return fmt.Errorf("buffered demo cancelled: %w", ctx.Err())
	case v := <-ch:
		logger.Printf("  receiver got: %d (len=%d cap=%d)", v, len(ch), cap(ch))
	}

	// Now there's room again.
	select {
	case <-ctx.Done():
		return fmt.Errorf("buffered demo cancelled: %w", ctx.Err())
	case ch <- 3:
		logger.Printf("  sender sent: %d (len=%d cap=%d)", 3, len(ch), cap(ch))
	}

	close(ch)
	for v := range ch {
		logger.Printf("  receiver draining: %d (len=%d cap=%d)", v, len(ch), cap(ch))
	}
	return nil
}

