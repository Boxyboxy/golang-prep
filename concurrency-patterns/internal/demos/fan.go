package demos

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// FanOutFanIn demonstrates:
// - fan-out: one input stream feeding multiple workers
// - fan-in: merging multiple result streams into one
func FanOutFanIn(ctx context.Context, logger *log.Logger) error {
	// Make sure the demo always completes quickly.
	demoCtx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()

	in := make(chan int)

	// Source
	go func() {
		defer close(in)
		for i := 1; i <= 10; i++ {
			select {
			case <-demoCtx.Done():
				return
			case in <- i:
				logger.Printf("source -> %d", i)
			}
		}
	}()

	// Fan-out: same input to N workers by having workers range over the same channel.
	const workers = 3
	outs := make([]<-chan int, 0, workers)
	for w := 1; w <= workers; w++ {
		outs = append(outs, fanWorker(demoCtx, w, in, logger))
	}

	// Fan-in: merge worker outputs into a single channel.
	out := merge(demoCtx, outs...)

	sum := 0
	for {
		select {
		case <-demoCtx.Done():
			return fmt.Errorf("fan-out/fan-in cancelled: %w", demoCtx.Err())
		case v, ok := <-out:
			if !ok {
				logger.Printf("fan-in complete; sum=%d", sum)
				return nil
			}
			logger.Printf("sink <- %d", v)
			sum += v
		}
	}
}

func fanWorker(ctx context.Context, id int, in <-chan int, logger *log.Logger) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				// Simulate work.
				time.Sleep(25 * time.Millisecond)
				res := v * v
				select {
				case <-ctx.Done():
					return
				case out <- res:
					logger.Printf("worker %d processed %d -> %d", id, v, res)
				}
			}
		}
	}()
	return out
}

// merge fan-ins many channels into one, closing the output once all inputs are drained.
func merge(ctx context.Context, chans ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	output := func(ch <-chan int) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-ch:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- v:
				}
			}
		}
	}

	wg.Add(len(chans))
	for _, ch := range chans {
		go output(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

