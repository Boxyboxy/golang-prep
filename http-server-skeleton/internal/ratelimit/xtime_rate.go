package ratelimit

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

// XTimeLimiter wraps golang.org/x/time/rate (a token bucket implementation).
//
// Key ideas:
// - rate.Limit is "events per second" (with sub-second precision)
// - burst is the max bucket size (how many tokens can accumulate)
// - Allow() is non-blocking: true means a token was consumed; false means limited
//
// This is a production-friendly default because it is well-tested and supports
// additional patterns (Reserve, Wait, per-key limiters, etc.).
type XTimeLimiter struct {
	limiter *rate.Limiter
}

// NewXTimeLimiter creates a limiter allowing rps requests/second with the given burst.
func NewXTimeLimiter(rps float64, burst int) *XTimeLimiter {
	if rps <= 0 {
		rps = 1
	}
	if burst < 1 {
		burst = 1
	}
	return &XTimeLimiter{
		limiter: rate.NewLimiter(rate.Limit(rps), burst),
	}
}

func (l *XTimeLimiter) Allow() bool {
	return l.limiter.Allow()
}

func (l *XTimeLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow() {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")

			// Optional: suggest when to retry. The exact value is non-trivial without Reserve/Wait,
			// so we provide a conservative 1s here for boilerplate purposes.
			w.Header().Set("Retry-After", strconv.Itoa(1))

			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"too many requests"}}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// MiddlewareWait is a variant that will wait for a token up to maxWait.
// Useful when you prefer smoothing over hard rejection.
func (l *XTimeLimiter) MiddlewareWait(maxWait time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := contextWithTimeout(r.Context(), maxWait)
			defer cancel()

			if err := l.limiter.Wait(ctx); err != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Retry-After", strconv.Itoa(1))
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"too many requests"}}` + "\n"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// contextWithTimeout exists to avoid pulling context into every callsite; it keeps
// this file's imports small/explicit for teaching purposes.
func contextWithTimeout(parentCtx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return parentCtx, func() {}
	}
	return context.WithTimeout(parentCtx, d)
}
