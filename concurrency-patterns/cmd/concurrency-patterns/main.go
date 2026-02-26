package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"concurrency-patterns/internal/demos"
)

func main() {
	var (
		demo       = flag.String("demo", "all", "which demo to run: all, goroutines, channels, select, workerpool, cancel, mutex, fan, leaks")
		timeout    = flag.Duration("timeout", 5*time.Second, "overall timeout for the selected demo(s)")
		unsafeLeak = flag.Bool("unsafe-leak", false, "run the intentionally-leaky example (for learning). The process still exits, but the goroutine doesn't have a shutdown path.")
	)
	flag.Parse()

	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	run := func(name string, fn func(context.Context, *log.Logger) error) {
		logger.Printf("=== demo: %s ===", name)
		start := time.Now()
		if err := fn(ctx, logger); err != nil {
			logger.Printf("demo %s: ERROR: %v", name, err)
			os.Exit(1)
		}
		logger.Printf("demo %s: done in %s", name, time.Since(start).Truncate(time.Microsecond))
		fmt.Println()
	}

	switch strings.ToLower(strings.TrimSpace(*demo)) {
	case "all":
		run("goroutines + waitgroup", demos.GoroutinesAndWaitGroup)
		run("channels (buffered + unbuffered)", demos.ChannelsBufferedAndUnbuffered)
		run("select", demos.SelectPatterns)
		run("worker pool", demos.WorkerPool)
		run("context cancellation", demos.ContextCancellation)
		run("mutex vs rwmutex", demos.MutexVsRWMutex)
		run("fan-out / fan-in", demos.FanOutFanIn)
		run("goroutine leaks", func(ctx context.Context, l *log.Logger) error {
			return demos.GoroutineLeaks(ctx, l, *unsafeLeak)
		})
	case "goroutines":
		run("goroutines + waitgroup", demos.GoroutinesAndWaitGroup)
	case "channels":
		run("channels (buffered + unbuffered)", demos.ChannelsBufferedAndUnbuffered)
	case "select":
		run("select", demos.SelectPatterns)
	case "workerpool":
		run("worker pool", demos.WorkerPool)
	case "cancel":
		run("context cancellation", demos.ContextCancellation)
	case "mutex":
		run("mutex vs rwmutex", demos.MutexVsRWMutex)
	case "fan":
		run("fan-out / fan-in", demos.FanOutFanIn)
	case "leaks":
		run("goroutine leaks", func(ctx context.Context, l *log.Logger) error {
			return demos.GoroutineLeaks(ctx, l, *unsafeLeak)
		})
	default:
		fmt.Fprintf(os.Stderr, "unknown -demo %q\n", *demo)
		flag.Usage()
		os.Exit(2)
	}
}

