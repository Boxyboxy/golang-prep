# concurrency-patterns (Go)

A small Go boilerplate project that **exhibits common Go concurrency patterns** with runnable demos:

- **Goroutines**
- **Channels** (buffered + unbuffered)
- **Worker pools**
- **Context cancellation**
- **sync.Mutex vs sync.RWMutex**
- **WaitGroups**
- **select**
- **Fan-out / fan-in**
- **Goroutine leaks** (causes + prevention)

## Running

Run everything:

```bash
go run ./cmd/concurrency-patterns -demo all
```

Run a single demo:

```bash
go run ./cmd/concurrency-patterns -demo workerpool
go run ./cmd/concurrency-patterns -demo channels
go run ./cmd/concurrency-patterns -demo fan
```

Increase overall timeout (applies to the selected demo(s)):

```bash
go run ./cmd/concurrency-patterns -demo all -timeout 10s
```

Run the *intentionally-leaky* example (for learning):

```bash
go run ./cmd/concurrency-patterns -demo leaks -unsafe-leak
```

## Where each pattern lives

- **Goroutines + WaitGroup**: `internal/demos/goroutines_waitgroup.go`
- **Channels (buffered + unbuffered)**: `internal/demos/channels.go`
- **select**: `internal/demos/select.go`
- **Worker pool**: `internal/demos/workerpool.go` (includes the requested `worker(id int, jobs <-chan int, results chan<- int)` boilerplate)
- **Context cancellation**: `internal/demos/context_cancel.go`
- **Mutex vs RWMutex**: `internal/demos/mutexes.go`
- **Fan-out / fan-in**: `internal/demos/fan.go` (see `merge(...)`)
- **Goroutine leaks**: `internal/demos/leaks.go`

## Fan-out / fan-in (what it means)

- **Fan-out**: take a single stream of work and distribute it across multiple goroutines (often a pool of workers) to increase throughput.
  - In this repo: multiple workers all read from the same input channel (`in <-chan int`).
- **Fan-in**: take multiple result streams (channels) and merge them into one.
  - In this repo: `merge(ctx, ...<-chan int) <-chan int` forwards values from each worker output channel into one channel and closes it when all inputs are done.

## What causes goroutine leaks

In Go, goroutines don’t have a built-in “kill” mechanism. A goroutine **leaks** when it continues running (or stays blocked) and **the program has lost the ability to stop it**, typically in a long-running process (server/daemon).

Common causes:

- **Blocked send**: goroutine tries to send to a channel but nobody receives (or receiver is gone).
- **Blocked receive**: goroutine is waiting to receive but nobody will ever send (or sender is gone).
- **Range over never-closed channel**: `for v := range ch { ... }` never ends because the sender never closes `ch`.
- **Missing cancellation path**: goroutine loops without checking `ctx.Done()` or a `done` channel.
- **Tickers/timers**: using `time.Ticker` in long-lived goroutines and forgetting to call `ticker.Stop()` (or leaking timers inside loops).

## How to prevent goroutine leaks

Practical guardrails:

- **Use context**: accept a `context.Context` and exit on `select { case <-ctx.Done(): return }`.
- **Close channels**: the **sender** should close the channel when no more values will be sent, so receivers can terminate (`range ch` ends).
- **Design for shutdown**: every goroutine you start should have a clear, reliable termination condition.
- **Bound concurrency**: use worker pools / semaphores instead of launching unbounded goroutines.
- **Stop tickers**: always `defer ticker.Stop()` when you create a ticker.

