package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"http-server-skeleton/internal/handler"
	"http-server-skeleton/internal/ratelimit"
	"http-server-skeleton/internal/store"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)

	userStore := store.NewMemoryUserStore()
	h := handler.New(handler.Deps{
		Logger:    logger,
		UserStore: userStore,
	})

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	// ---- Rate limiting boilerplate ----
	//
	// Option A (learning/default): time.Ticker + buffered channel token bucket
	// tb := ratelimit.NewTokenBucketTicker(200*time.Millisecond /* 5 rps */, 10 /* burst */)
	// defer tb.Stop()
	// r.Use(tb.Middleware)
	//
	// Option B (recommended for production): golang.org/x/time/rate (token bucket)
	// This repo includes an implementation behind a build tag:
	//
	//   go run -tags xtime ./cmd/server
	//
	// (If your environment uses a restricted GOPROXY, you may need to temporarily run with
	// GOPROXY=direct so Go can fetch golang.org/x/time.)
	//
	rl := ratelimit.NewXTimeLimiter(5 /* rps */, 10 /* burst */)
	r.Use(rl.Middleware)

	r.Get("/health", h.Health)
	r.Post("/users", h.CreateUser)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() { // server is run in a goroutine so main will reach ctx.Done() if context is cancelled
		logger.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { // blocking
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel() // go routine exits

	logger.Printf("shutting down")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("shutdown error: %v", err)
	}
}
