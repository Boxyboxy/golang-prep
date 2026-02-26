package demos

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// MutexVsRWMutex contrasts sync.Mutex (exclusive lock) with sync.RWMutex (shared reads, exclusive writes).
func MutexVsRWMutex(ctx context.Context, logger *log.Logger) error {
	logger.Printf("mutex run...")
	m1, err := runMutex(ctx)
	if err != nil {
		return err
	}
	logger.Printf("  mutex: reads=%d writes=%d took=%s", m1.reads, m1.writes, m1.took)

	logger.Printf("rwmutex run...")
	m2, err := runRWMutex(ctx)
	if err != nil {
		return err
	}
	logger.Printf("  rwmutex: reads=%d writes=%d took=%s", m2.reads, m2.writes, m2.took)

	logger.Printf("note: RWMutex helps when you have many readers + few writers; it is not always faster.")
	return nil
}

type metrics struct {
	reads  int
	writes int
	took   time.Duration
}

func runMutex(ctx context.Context) (metrics, error) {
	// Shared state.
	var (
		mu sync.Mutex
		m  = map[string]int{"x": 0}
	)

	const (
		readers  = 6
		writers  = 2
		duration = 120 * time.Millisecond
	)

	runCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	var (
		wg     sync.WaitGroup
		reads  atomic.Int64
		writes atomic.Int64
	)

	doRead := func() {
		defer wg.Done()
		for {
			select {
			case <-runCtx.Done():
				return
			default:
			}

			mu.Lock()
			_ = m["x"]
			mu.Unlock()
			reads.Add(1)
		}
	}

	doWrite := func() {
		defer wg.Done()
		for {
			select {
			case <-runCtx.Done():
				return
			default:
			}

			mu.Lock()
			m["x"]++
			mu.Unlock()
			writes.Add(1)
			time.Sleep(1 * time.Millisecond) // make writes a bit "heavier"
		}
	}

	start := time.Now()
	wg.Add(readers + writers)
	for i := 0; i < readers; i++ {
		go doRead()
	}
	for i := 0; i < writers; i++ {
		go doWrite()
	}
	wg.Wait()

	if err := runCtx.Err(); err != nil && ctx.Err() != nil {
		return metrics{}, fmt.Errorf("mutex run cancelled: %w", err)
	}
	return metrics{reads: int(reads.Load()), writes: int(writes.Load()), took: time.Since(start)}, nil
}

func runRWMutex(ctx context.Context) (metrics, error) {
	// Shared state.
	var (
		mu sync.RWMutex
		m  = map[string]int{"x": 0}
	)

	const (
		readers  = 6
		writers  = 2
		duration = 120 * time.Millisecond
	)

	runCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	var (
		wg     sync.WaitGroup
		reads  atomic.Int64
		writes atomic.Int64
	)

	doRead := func() {
		defer wg.Done()
		for {
			select {
			case <-runCtx.Done():
				return
			default:
			}

			mu.RLock()
			_ = m["x"]
			mu.RUnlock()
			reads.Add(1)
		}
	}

	doWrite := func() {
		defer wg.Done()
		for {
			select {
			case <-runCtx.Done():
				return
			default:
			}

			mu.Lock()
			m["x"]++
			mu.Unlock()
			writes.Add(1)
			time.Sleep(1 * time.Millisecond)
		}
	}

	start := time.Now()
	wg.Add(readers + writers)
	for i := 0; i < readers; i++ {
		go doRead()
	}
	for i := 0; i < writers; i++ {
		go doWrite()
	}
	wg.Wait()

	if err := runCtx.Err(); err != nil && ctx.Err() != nil {
		return metrics{}, fmt.Errorf("rwmutex run cancelled: %w", err)
	}
	return metrics{reads: int(reads.Load()), writes: int(writes.Load()), took: time.Since(start)}, nil
}

