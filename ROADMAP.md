# Godis Roadmap

A Redis clone in Go, built stage by stage. Each stage ends with something testable.
Use real `redis-cli` as the client from Stage 1 onward.

---

## Stage 0 — Setup
- [ ] `go mod init`
- [ ] Layout: `cmd/godis`, `internal/{resp,server,store,commands}`
- [ ] Install `redis-server` + `redis-cli` locally for comparison
- [ ] Read the [RESP protocol spec](https://redis.io/docs/reference/protocol-spec/)

**Done when:** project builds and runs a server that does nothing.

## Stage 1 — TCP Server
- [ ] `net.Listen("tcp", ":6379")` + accept loop
- [ ] One goroutine per connection
- [ ] Reply hardcoded `+PONG\r\n`
- [ ] Handle client disconnect (`io.EOF`)

**Done when:** `redis-cli PING` → `PONG`; multiple clients can connect at once.

## Stage 2 — RESP Parser / Writer
- [ ] Parse simple string `+`
- [ ] Parse error `-`
- [ ] Parse integer `:`
- [ ] Parse bulk string `$` (incl. null `$-1`)
- [ ] Parse array `*`
- [ ] Use `bufio.Reader`; handle partial reads
- [ ] Handle pipelining (many commands in one packet)
- [ ] Writer: serialize Go values → RESP
- [ ] (Optional) RESP3 types

**Done when:** unit tests for every type incl. malformed input pass; `redis-cli ECHO hello` works.

## Stage 3 — Command Dispatch
- [ ] Command table `map[string]handler`, case-insensitive
- [ ] Arg-count validation with Redis-style errors (`-ERR wrong number of arguments for 'get' command`)
- [ ] `PING`, `ECHO`
- [ ] `COMMAND` stub (keeps redis-cli happy)

**Done when:** unknown command returns `-ERR unknown command`.

## Stage 4 — Key-Value Store (Strings)
- [ ] Decide concurrency model: `sync.RWMutex` / single owner goroutine (actor) / sharded map
- [ ] `SET`, `GET`, `DEL`, `EXISTS`
- [ ] `INCR`, `DECR`, `INCRBY`
- [ ] `APPEND`, `STRLEN`
- [ ] `MSET`, `MGET`
- [ ] `SET` options: `NX`, `XX`, `GET`

**Done when:** concurrent `INCR` test gives exact count; `go test -race` clean.

## Stage 5 — Expiry (TTL)
- [ ] Store `expiresAt` per key
- [ ] `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST`
- [ ] `SET ... EX/PX`
- [ ] Lazy expiry (check on access, delete if expired)
- [ ] Active expiry (background ticker: sample 20 keys with TTL, repeat if >25% expired)

**Done when:** expired keys vanish and memory doesn't grow forever.

## Stage 6 — More Data Types
### Lists
- [ ] Backing structure (doubly linked list / deque)
- [ ] `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LRANGE`, `LLEN`
### Hashes
- [ ] `HSET`, `HGET`, `HDEL`, `HGETALL`, `HLEN`
### Sets
- [ ] `SADD`, `SREM`, `SMEMBERS`, `SISMEMBER`
- [ ] `SINTER`, `SUNION`
### Sorted Sets
- [ ] Implement skip list yourself
- [ ] `ZADD`, `ZRANGE`, `ZRANK`, `ZSCORE`, `ZREM`
### Common
- [ ] `TYPE` command
- [ ] `WRONGTYPE` errors on type mismatch

**Done when:** each type has tests; type mismatches return correct error.

## Stage 7 — Persistence
### RDB snapshot
- [ ] `SAVE` — dump dataset to file
- [ ] `BGSAVE` — dump in background
- [ ] Load snapshot on startup
- [ ] (Optional) real RDB format instead of custom binary
### AOF
- [ ] Append every write command (as RESP) to file
- [ ] Replay AOF on startup
- [ ] fsync policies: `always`, `everysec`, `no`
- [ ] (Later) `BGREWRITEAOF` compaction

**Done when:** kill server, restart, data still there.

## Stage 8 — Pub/Sub
- [ ] `SUBSCRIBE`, `UNSUBSCRIBE`, `PUBLISH`
- [ ] `PSUBSCRIBE` (pattern matching)
- [ ] Restrict allowed commands in subscribe mode
- [ ] Fan-out via channels; handle slow subscribers

**Done when:** two `redis-cli` windows can chat.

## Stage 9 — Transactions
- [ ] `MULTI` / `EXEC` / `DISCARD` — per-connection command queue, atomic execution
- [ ] `WATCH` — optimistic locking via key versions; abort `EXEC` on change

**Done when:** `EXEC` correctly aborts after another client touches a watched key.

## Stage 10 — Blocking Commands
- [ ] `BLPOP`, `BRPOP` with timeout
- [ ] Per-key waiter list; wake on push

## Stage 11 — Replication (Advanced)
- [ ] `REPLICAOF host port`
- [ ] Handshake: `PING` → `REPLCONF` → `PSYNC`
- [ ] Master sends full snapshot, then streams write commands
- [ ] Track replication offset
- [ ] `WAIT` command

**Done when:** write on master appears on replica.

## Stage 12 — Production Polish
- [ ] Config file + CLI flags (port, persistence paths, `maxmemory`)
- [ ] Eviction: `maxmemory` with approximate LRU/LFU (sampling)
- [ ] `INFO`, `DBSIZE`, `FLUSHALL`
- [ ] `KEYS` (glob patterns), `SCAN` with cursor
- [ ] `AUTH` / password protection
- [ ] Graceful shutdown on SIGINT (save snapshot)
- [ ] Benchmark with `redis-benchmark -p 6379` vs real Redis
- [ ] Profile with `pprof`

## Bonus
- [ ] Lua scripting (`EVAL`, via gopher-lua)
- [ ] Streams (`XADD`, `XREAD`)
- [ ] Cluster mode (hash slots)
- [ ] Event-loop server (epoll/kqueue) vs goroutines — compare performance

---

## Tips
- **Testing:** use `go-redis` as a client in integration tests; or diff responses of real Redis vs godis for the same commands.
- **Concurrency model:** decide early. A single goroutine owning the data (message passing) is easiest to keep correct and mirrors real Redis. A mutex is simpler at first but makes `MULTI`/`WATCH` and blocking commands harder.
- **References:**
  - [CodeCrafters: Build your own Redis](https://app.codecrafters.io/courses/redis)
  - Redis source (readable C): `t_string.c`, `t_zset.c`, `expire.c`

Stages 1–6 = working, useful Redis. Stages 7–11 = deep learning.
