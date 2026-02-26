package ratelimit

import (
	"net/http"
	"strconv"
	"time"
)

// TokenBucketTicker is a minimal token-bucket rate limiter implemented with:
// - a buffered channel representing available tokens
// - a time.Ticker that refills tokens over time up to capacity (burst)
//
// Concept:
// - tokens accumulate at a steady rate (refill interval)
// - each request consumes 1 token
// - if no token is available, the request is rejected (HTTP 429)
//
// This is great for learning and small apps; for more robust behavior (reservations,
// per-key limiters, better time handling) prefer golang.org/x/time/rate.
type TokenBucketTicker struct {
	tokens chan struct{}
	stop   chan struct{}
}

// NewTokenBucketTicker creates a token bucket that refills 1 token every refillInterval,
// up to burst tokens.
func NewTokenBucketTicker(refillInterval time.Duration, burst int) *TokenBucketTicker {
	if burst < 1 {
		burst = 1
	}

	tb := &TokenBucketTicker{
		tokens: make(chan struct{}, burst),
		stop:   make(chan struct{}),
	}

	// Start "full" (common token bucket behavior).
	for i := 0; i < burst; i++ {
		tb.tokens <- struct{}{}
	}

	t := time.NewTicker(refillInterval)
	go func() {
		defer t.Stop()
		for {
			select {
			case <-tb.stop:
				return
			case <-t.C:
				// Non-blocking refill (cap at burst).
				select {
				case tb.tokens <- struct{}{}:
				default:
				}
			}
		}
	}()

	return tb
}

// Stop stops the refill goroutine. Call this on process shutdown if you create a bucket
// that outlives request handling.
func (tb *TokenBucketTicker) Stop() {
	select {
	case <-tb.stop:
		return
	default:
		close(tb.stop)
	}
}

func (tb *TokenBucketTicker) Allow() bool {
	select {
	case <-tb.tokens:
		return true
	default:
		return false
	}
}

// Middleware returns a net/http middleware that enforces the token bucket.
func (tb *TokenBucketTicker) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !tb.Allow() {
			// Minimal boilerplate response; keep dependencies low at middleware level.
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Retry-After", strconv.Itoa(1))
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"too many requests"}}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
