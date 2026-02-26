### http-server-skeleton (Go)

Small “production-ish” HTTP server skeleton using:

- **Router**: `chi` (`net/http` compatible)
- **Middleware**: request id, real ip, logger, recoverer, timeout
- **JSON**: safe decode (1MiB limit, unknown-field rejection, single JSON value), consistent JSON responses
- **Errors**: structured JSON error responses + validation errors
- **Context**: request context + server shutdown context + store uses `ctx`
- **Rate limiting**: middleware boilerplate showing token bucket via `time.Ticker` vs `golang.org/x/time/rate`

### Run

```bash
go run ./cmd/server
```

Server listens on `:8080`.

### Rate limiting

This repo includes two token-bucket implementations under `internal/ratelimit/`:

- **`time.Ticker` + buffered channel** (`TokenBucketTicker`): easiest to understand.
- **`golang.org/x/time/rate`** (`XTimeLimiter`): recommended for production (behind build tag `xtime`).

The router currently enables the ticker version in `cmd/server/main.go`.

To run with the `x/time/rate` version:

```bash
go run -tags xtime ./cmd/server
```

If your machine has a restricted `GOPROXY` (common in corporate setups), you may need:

```bash
GOPROXY=direct go run -tags xtime ./cmd/server
```

### Try it

- **Health**

```bash
curl -sS localhost:8080/health
```

- **Create user**

```bash
curl -sS -X POST localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada Lovelace","email":"ada@example.com"}'
```

- **Validation error**

```bash
curl -sS -X POST localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"","email":"not-an-email"}'
```

