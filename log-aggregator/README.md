# log-aggregator

Small Go service that **ingests logs out of order** and **publishes them in order** using a configurable “max out-of-order” window.

## How ordering works

Each ingested log has a timestamp. The aggregator tracks the **latest timestamp seen** ($T_{max}$) and holds events in a min-heap ordered by timestamp.

It publishes any event with:

$$
timestamp \le (T_{max} - maxOutOfOrder)
$$

This is a common “watermark” approach: you trade a small, bounded delay for correct ordering under bounded lateness.

## Run

```bash
go run ./cmd/log-aggregator \
  -addr :8080 \
  -max-out-of-order 2s \
  -flush-interval 200ms
```

## Ingest logs

Endpoint: `POST /ingest` (JSON)

Example (send out of order):

```bash
now="$(date -u +%Y-%m-%dT%H:%M:%S)"

curl -sS -X POST localhost:8080/ingest -H 'content-type: application/json' -d "{
  \"timestamp\":\"${now}.300Z\",
  \"source\":\"app\",
  \"level\":\"INFO\",
  \"message\":\"third\"
}"

curl -sS -X POST localhost:8080/ingest -H 'content-type: application/json' -d "{
  \"timestamp\":\"${now}.100Z\",
  \"source\":\"app\",
  \"level\":\"INFO\",
  \"message\":\"first\"
}"

curl -sS -X POST localhost:8080/ingest -H 'content-type: application/json' -d "{
  \"timestamp\":\"${now}.200Z\",
  \"source\":\"app\",
  \"level\":\"INFO\",
  \"message\":\"second\"
}"
```

## Subscribe (publish stream)

Endpoint: `GET /subscribe` (Server-Sent Events)

```bash
curl -N localhost:8080/subscribe
```

You should see events emitted in timestamp order (after the out-of-order window delay).

## Health

`GET /healthz`

