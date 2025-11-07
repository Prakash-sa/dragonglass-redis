# Dragonglass Redis (Go)

A production-grade, Redis-inspired key–value server written in Go with:

- RESP protocol (subset) for compatibility with `redis-cli`-like clients
- In-memory sharded store with lock striping
- TTLs with hierarchical timing wheels
- Append-Only File (AOF) with fsync every second and rewrite/compaction
- Periodic snapshots (RDB-like) and recovery
- Async replication (leader → followers) via AOF stream
- Metrics (`/metrics`) via Prometheus and runtime profiling via `pprof`
- Graceful shutdown and integrity checks
- Proxy (gateway) with consistent hashing for horizontal scale
- Minimal Go client (single-node & hashring aware)
- Docker & docker-compose; basic k8s manifests

## Quick start

```bash
make build
./bin/server -config ./configs/example.yaml
```

Or with Docker:

```bash
docker-compose up --build
```

## Protocol

Subset of Redis commands (case-insensitive):

- `PING` → `PONG`
- `SET key value [EX seconds] [PX ms]`
- `GET key`
- `DEL key1 [key2 ...]` → integer deleted count
- `INCR key`
- `MGET key1 [key2 ...]`
- `EXPIRE key seconds`
- `PERSIST key`
- `INFO`
- `REPLCONF FOLLOW host:port` (follower)
- `REPLCONF STATUS` (returns role and offsets)
- `FLUSHALL` (dangerous; disabled by default via config)

## Observability

- Prometheus metrics at `http://127.0.0.1:<http_port>/metrics`
- pprof at `http://127.0.0.1:<http_port>/debug/pprof/`

## Scaling

Run multiple `server` instances and front them with `proxy` (consistent hashing). The proxy understands RESP and routes requests to shards based on key hashing.

## Repo layout

- `cmd/server`: the KV server
- `cmd/proxy`: stateless routing proxy (consistent hashing)
- `cmd/cli`: simple CLI to interact (also demonstrates the Go client)
- `internal/...`: core packages (store, resp, persist, replication, cluster)
- `pkg/client`: library client (single-node + hashring multi-node)

## Configuration

See `configs/example.yaml`. Key options:

- `data_dir`: persistence files (AOF/snapshots)
- `aof`: enabled, fsync interval, rewrite thresholds
- `snapshot`: enabled, interval
- `replication`: leader/follower settings
- `http`: port for metrics/pprof
- `tcp`: port for RESP

## Security

This demo does not include TLS or auth by default. Add mTLS termination at the proxy/load balancer or extend the TCP server to wrap with TLS.

