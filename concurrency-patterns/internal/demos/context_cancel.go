package demos

import (
	"context"
	"log"
	"sync"
	"time"
)

// ContextCancellation demonstrates cancellation via context.Context and select { case <-ctx.Done(): ... }.
func ContextCancellation(ctx context.Context, logger *log.Logger) error {
	// Make a shorter-lived context for the demo (even if the CLI timeout is large).
	demoCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()

	jobs := make(chan int)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-demoCtx.Done():
				logger.Printf("worker: exiting on cancellation: %v", demoCtx.Err())
				return
			case j, ok := <-jobs:
				if !ok {
					logger.Printf("worker: jobs closed; exiting")
					return
				}
				// Simulate work that periodically checks for cancellation.
				logger.Printf("worker: start job %d", j)
				select {
				case <-demoCtx.Done():
					logger.Printf("worker: job %d cancelled mid-flight: %v", j, demoCtx.Err())
					return
				case <-time.After(80 * time.Millisecond):
					logger.Printf("worker: finished job %d", j)
				}
			}
		}
	}()

	// Producer: try to send jobs until cancelled.
	sendJob := func(j int) error {
		select {
		case <-demoCtx.Done():
			return demoCtx.Err()
		case jobs <- j:
			logger.Printf("producer: sent job %d", j)
			return nil
		}
	}

	_ = sendJob(1)
	_ = sendJob(2) // this one often gets cancelled depending on timing

	close(jobs)
	wg.Wait()

	// Cancellation is expected in this demo; treat it as success.
	if err := demoCtx.Err(); err != nil {
		logger.Printf("demo ended due to expected cancellation: %v", err)
	}
	return nil
}

