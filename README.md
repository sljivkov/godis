# godis

A small Redis-compatible key-value server written in Go, built as a learning project.

It speaks the [RESP](https://redis.io/docs/latest/develop/reference/protocol-spec/) protocol over TCP, so you can talk to it with `redis-cli`.

## Features

- TCP server on `:6379`, one goroutine per connection
- RESP request parsing and responses (simple strings, errors, bulk strings, null)
- Commands: `PING`, `GET`, `SET`
- Pluggable storage via the `store.Storer` interface
  - `store/kv` — in-memory map with a capacity limit
  - `store/ttl` — in-memory map with per-key expiry
- Logging middleware that wraps any `Storer` using `log/slog`

## Project layout

```
.
├── main.go          # TCP listener and connection loop
├── handler.go       # RESP parsing and command dispatch
├── middleware.go    # logging wrapper for store.Storer
├── resp/            # RESP response helpers
└── store/
    ├── store.go     # Storer interface and errors
    ├── kv/          # capacity-limited KV store
    └── ttl/         # TTL-based store
```

## Getting started

Requires Go 1.27+.

```sh
go run .
```

In another terminal:

```sh
redis-cli -p 6379 PING
# PONG
redis-cli -p 6379 SET name godis
# OK
redis-cli -p 6379 GET name
# "godis"
```

## Tests

```sh
go test ./...
```

## Roadmap

- `DEL`, `EXISTS`, `KEYS`
- Concurrency-safe stores
- Expiry commands (`EXPIRE`, `TTL`)
- Persistence
