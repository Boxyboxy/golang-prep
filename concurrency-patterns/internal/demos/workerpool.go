package demos

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// Example worker pool boilerplate (exact signature requested):
//
//	func worker(id int, jobs <-chan int, results chan<- int) {
//	    for j := range jobs {
//	        results <- j * 2
//	    }
//	}
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		// Pretend the work takes time.
		time.Sleep(20 * time.Millisecond)
		results <- j * 2
	}
}

// WorkerPool runs a classic bounded-concurrency worker pool using channels + WaitGroup.
func WorkerPool(ctx context.Context, logger *log.Logger) error {
	const (
		numJobs    = 8
		numWorkers = 3
	)

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers.
	var wg sync.WaitGroup
	wg.Add(numWorkers)
	for w := 1; w <= numWorkers; w++ {
		id := w
		go func() {
			defer wg.Done()
			worker(id, jobs, results)
			logger.Printf("worker %d exited", id)
		}()
	}

	// Feed jobs (sender closes jobs).
	for j := 1; j <= numJobs; j++ {
		select {
		case <-ctx.Done():
			close(jobs)
			return fmt.Errorf("workerpool cancelled while enqueueing jobs: %w", ctx.Err())
		case jobs <- j:
			logger.Printf("enqueued job %d", j)
		}
	}
	close(jobs)

	// Close results after workers finish (so receivers can range over results).
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results.
	sum := 0
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("workerpool cancelled while collecting results: %w", ctx.Err())
		case r, ok := <-results:
			if !ok {
				logger.Printf("all results received; sum=%d", sum)
				return nil
			}
			logger.Printf("got result %d", r)
			sum += r
		}
	}
}

