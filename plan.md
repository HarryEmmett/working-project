# Backend Project Plan

Backend projects built on a small shared platform: bulk import, ticket system, live scores (WebSockets), betting (virtual coins), and a log platform. Mostly Go, with one Node service chosen specifically to learn how to spot event-loop blocking. Metrics and observability are built in from Phase 1, and auth comes last.

## Goals

- Learn: queues, idempotency, concurrency/data integrity, real-time connections, high-throughput ingest, reliability, and how to measure all of it.
- Finish: every phase ends with something that works and a "done when" test, so stopping at any point still leaves a finished piece.

## Build order and why

| # | Phase | Why it's here |
|---|---|---|
| 1 | Foundation + observability | Everything after this gets measured for free. |
| 2 | Queue library | Imports, ticket holds, bet settlement and log retention all need it. |
| 3 | Bulk import | First real queue workload. Streaming, partial failure, idempotency. |
| 4 | Webhook sender (Node) + blocking lab | Small, and gives the next phases real "send an event" behavior. Fixes your Node blind spot early. |
| 5 | Ticket system | Teaches transactions and contention. Betting reuses these lessons. |
| 6 | Live scores (WebSockets) | New skill: long-lived connections and fan-out. Independent of betting. |
| 7 | Betting (virtual coins) | Needs the queue (settlement), transactions (from tickets) and the hub (live odds). |
| 8 | Log platform | Performance-focused. Can ingest access logs from everything built so far. |
| 9 | Auth | Applied to a finished system, so you know exactly what needs protecting. |

**Natural stopping points:** after Phase 5 you have a complete backend portfolio (queue, import, tickets, metrics). After Phase 7 you have a real-time app. Everything past that is a bonus.

## Stack

| Concern | Choice |
|---|---|
| Main language | Go |
| Node language | Node (TypeScript optional) for the webhook sender and tooling |
| HTTP | stdlib `net/http` + `chi` |
| WebSockets | `coder/websocket` (or `gorilla/websocket`) |
| DB | Postgres (`pgx`) |
| Cache / pub-sub / rate limits | Redis (pub/sub from Phase 6 onward) |
| Migrations | `golang-migrate` |
| Tests | stdlib `testing` + `testcontainers-go` |
| Metrics | Prometheus + Grafana (`prometheus/client_golang`, `prom-client` for Node) |
| Profiling | Go `pprof`, Node `clinic` / `--cpu-prof` |
| Tracing (later) | OpenTelemetry + Jaeger or Tempo |
| Load testing | `k6` (HTTP and WebSocket), `vegeta` (quick checks) |
| Local env | Docker Compose |

## Repo layout

```
/
  plan.md
  docker-compose.yml          # postgres, redis, prometheus, grafana
  Makefile
  backlog.md
  /deploy
    prometheus.yml
    /grafana
      /dashboards             # committed JSON dashboards
      /provisioning
  /pkg                        # shared Go libraries
    /config
    /logger
    /db
    /metrics                  # HTTP + WebSocket metrics helpers
    /queue                    # the shared job queue
    /hub                      # WebSocket hub (Phase 6)
    /ledger                   # double-entry ledger (Phase 7)
    /auth                     # built last (Phase 9)
  /services
    /api                      # Go: main HTTP API (import, tickets, bets)
    /worker                   # Go: queue workers
    /live                     # Go: live scores WebSocket service + match simulator
    /logs                     # Go: log ingest platform
    /webhooks                 # Node: webhook sender
  /tools
    /loadgen                  # k6 scripts
  /docs
    phase-1.md ... phase-9.md
```

## Monorepo conventions

A monorepo is about where the code lives, not how it runs. Each service is still its own program with its own `main.go`, container and port.

**Setup**
- **Go:** a single `go.mod` at the repo root (module path e.g. `github.com/yourname/backend-lab`). Only move to `go.work` with multiple modules if you ever need separate versioning, which you don't here.
- **Node:** `/services/webhooks` has its own `package.json` and lockfile. No npm workspaces needed.
- **Docker:** one Dockerfile per service, built with the repo root as the build context so it can see `/pkg`. Use multi-stage builds so Go binaries stay small.
- **CI:** path filters so a change to `/services/webhooks` doesn't rebuild everything. A change to `/pkg` runs all Go tests.
- **Makefile targets:** `make up`, `make down`, `make test`, `make lint`, `make load-test`, `make migrate`.

**How services talk to each other**
- **HTTP:** one service calls another's API, e.g. `api` -> `http://webhooks:3000` (Docker Compose gives each service a hostname).
- **The queue:** `api` enqueues a job, `worker` consumes it. No direct call between them.
- **Redis pub/sub:** `live` instances share match events.
- **Shared code** (queue library, metrics middleware, hub, ledger) is imported from `/pkg` at compile time, not called over the network.

**Import rules**
- Services may import `/pkg`. Services must **never** import another service's code.
- If two services need the same code, move it into `/pkg`, but only once a second service actually needs it. Keep `/pkg` small and boring.
- If a service needs another service's behavior, call it over the network or go through the queue.

## Shared services

1. **Foundation:** config, structured logging (`slog`), migrations, health endpoint, graceful shutdown, CI running tests.
2. **Metrics (`pkg/metrics`):** one HTTP middleware every service uses. Records request duration, request size, response size, status code, and in-flight requests, per route. See the Observability section.
3. **Queue library (`pkg/queue`):** Postgres-backed. Workers claim jobs with `SELECT ... FOR UPDATE SKIP LOCKED`. Supports retries with exponential backoff, dead-letter state, visibility timeout (so a killed worker's job gets reclaimed), and a status endpoint. Exposes its own metrics (queue depth, job duration, retries, dead jobs).
4. **Webhook sender (Node):** HMAC signing, retry policy, delivery log. Consumes events from Postgres/Redis.
5. **Hub (`pkg/hub`):** WebSocket connection manager with per-match subscriptions, bounded per-client buffers, heartbeats, and Redis fan-out across instances.
6. **Ledger (`pkg/ledger`):** double-entry accounting for virtual coins. Every transfer is two entries that sum to zero.
7. **Auth (`pkg/auth`):** API keys or JWT, plus basic roles. Built last. Until then, a tiny "dev user" middleware reads a user ID from an `X-User-ID` header, and routes are grouped so swapping in real auth is a one-line change per group.

### Starter schemas

```sql
-- Queue
CREATE TABLE jobs (
  id            BIGSERIAL PRIMARY KEY,
  queue         TEXT NOT NULL,
  payload       JSONB NOT NULL,
  status        TEXT NOT NULL DEFAULT 'queued',  -- queued | running | done | failed | dead
  attempts      INT NOT NULL DEFAULT 0,
  max_attempts  INT NOT NULL DEFAULT 5,
  run_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  locked_until  TIMESTAMPTZ,
  last_error    TEXT,
  idempotency_key TEXT UNIQUE,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX jobs_claim_idx ON jobs (queue, run_at) WHERE status = 'queued';

-- Match events (Phase 6): seq lets clients resume without gaps or duplicates
CREATE TABLE match_events (
  match_id   BIGINT NOT NULL,
  seq        BIGINT NOT NULL,
  type       TEXT NOT NULL,          -- kickoff | goal | card | sub | half_time | full_time
  payload    JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (match_id, seq)
);

-- Ledger (Phase 7): entries for a transaction must sum to zero
CREATE TABLE ledger_entries (
  id             BIGSERIAL PRIMARY KEY,
  transaction_id UUID NOT NULL,
  account_id     BIGINT NOT NULL,
  amount         BIGINT NOT NULL,    -- signed, in coins
  reason         TEXT NOT NULL,      -- deposit | bet_stake | bet_payout | refund
  idempotency_key TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (idempotency_key, account_id)
);
```

## Observability

### Tool choices

| Need | Tool | Why |
|---|---|---|
| Collect and store metrics | **Prometheus** | Standard, pull-based, works with every language, great histogram support. |
| Dashboards | **Grafana** | Pairs with Prometheus, dashboards can be committed as JSON. |
| Go instrumentation | **`prometheus/client_golang`** | Official client. Write one middleware, use everywhere. |
| Node instrumentation | **`prom-client`** | Same metric names and labels as Go so dashboards are reusable. Also exports event-loop lag. |
| Load generation | **k6** | Scripted scenarios, thresholds on p95/p99, supports WebSocket tests. |
| Finding why something is slow | **`pprof`** (Go), **`clinic`** (Node) | Metrics tell you *that* it's slow, profilers tell you *why*. |
| Tracing across services (later) | **OpenTelemetry** + Jaeger/Tempo | Only worth it once you have API -> queue -> webhook flows. |
| Single-binary alternative | **VictoriaMetrics** | Drop-in Prometheus replacement with better long retention, if you outgrow it. |

### What to collect

| Want | Metric | Type | Labels |
|---|---|---|---|
| Request count / requests per day | `http_requests_total` | Counter | `method`, `route`, `status` |
| Request time (p50/p95/p99) | `http_request_duration_seconds` | Histogram | `method`, `route`, `status` |
| Response size per endpoint | `http_response_size_bytes` | Histogram | `method`, `route` |
| Request size per endpoint | `http_request_size_bytes` | Histogram | `method`, `route` |
| Concurrent load | `http_requests_in_flight` | Gauge | `route` |
| Error rate | derived from `http_requests_total` by `status` | | |
| Queue health | `queue_depth`, `job_duration_seconds`, `job_retries_total`, `jobs_dead_total` | Gauge / Histogram / Counter | `queue` |
| DB health | `db_query_duration_seconds`, pool stats | Histogram / Gauge | `query` |
| WebSocket connections | `ws_connections_active` | Gauge | |
| WebSocket throughput | `ws_messages_sent_total` | Counter | `type` |
| WebSocket send latency | `ws_send_duration_seconds` | Histogram | |
| Slow-consumer drops | `ws_clients_dropped_total` | Counter | `reason` |
| Betting | `bets_placed_total`, `bets_rejected_total`, `settlement_duration_seconds` | Counter / Histogram | `reason` |
| Go runtime | goroutines, GC pauses, memory | built in | |
| Node event loop | `nodejs_eventloop_lag_p99_seconds` | built in via `prom-client` | |

### Example queries (PromQL)

```
# p95 and p99 latency per endpoint
histogram_quantile(0.95, sum by (le, route) (rate(http_request_duration_seconds_bucket[5m])))
histogram_quantile(0.99, sum by (le, route) (rate(http_request_duration_seconds_bucket[5m])))

# average response size per endpoint
sum by (route) (rate(http_response_size_bytes_sum[5m])) / sum by (route) (rate(http_response_size_bytes_count[5m]))

# requests per second, and per day
sum by (route) (rate(http_requests_total[5m]))
sum by (route) (increase(http_requests_total[24h]))

# error rate
sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))

# slow-consumer drops per minute
sum(rate(ws_clients_dropped_total[1m])) * 60
```

### Rules for good metrics

- **Label by route pattern, never the raw path.** Use `/events/{id}`, not `/events/123`. Raw paths create unbounded label values (cardinality explosion) and will break Prometheus. With `chi`, use `chi.RouteContext(r.Context()).RoutePattern()`.
- **Never use user IDs, emails, match IDs, or request IDs as labels.**
- **Pick histogram buckets on purpose.** Defaults are fine for APIs; add larger buckets for imports and smaller ones for ingest and WebSocket sends. Percentiles are estimates based on bucket edges.
- **Percentiles can't be averaged.** Aggregate buckets, then compute the quantile (as in the queries above).
- **Prometheus is not a long-term store by default** (15 days retention). For "requests per day" over months, either raise retention, use VictoriaMetrics, or dogfood your own log platform (see Phase 8).
- **Expose `/metrics` on the same service** and add the service to `prometheus.yml`. Keep it off any public routes once you deploy.

## Phases

### Phase 1: Foundation + observability (week 1)
- Monorepo, Docker Compose (Postgres, Redis, Prometheus, Grafana), config, logging, migrations, CI.
- Health endpoint and a couple of fake endpoints (one fast, one slow, one that returns a big body).
- `pkg/metrics` middleware: duration, request size, response size, status, in-flight, route-pattern labels.
- One committed Grafana dashboard: requests/sec, error rate, p50/p95/p99 per route, avg response size, requests in last 24h.
- **Done when:** `docker compose up` gives a working API, `make test` passes in CI, and a k6 run against the fake endpoints shows correct p95/p99 and response sizes in Grafana.

### Phase 2: Queue library (weeks 2-3)
- Enqueue, claim with `SKIP LOCKED`, ack/fail, backoff, dead state, status endpoint.
- Worker pool using goroutines, `context` cancellation, graceful shutdown.
- Queue metrics: depth, job duration, retries, dead jobs. Add them to the dashboard.
- **Done when:** you can kill a worker mid-job and the job is picked up again; two workers never run the same job (tested with `go test -race`); queue depth is visible in Grafana during a load run.

### Phase 3: Bulk import (weeks 3-5)
- Upload CSV, stream it (never load it fully into memory), validate rows, process in chunks via the queue.
- Row-level error report, partial failure handling, idempotency keys.
- **Done when:** a 1M-row file imports with a known set of bad rows, and the error report matches exactly. Memory stays flat during import (check the Go memory metrics).

### Phase 4: Webhook sender in Node (week 6)
- Signed deliveries, retries with backoff, delivery log table, replay endpoint.
- Used by the import service (import complete) and ticket system (purchase confirmed).
- Instrument with `prom-client` using the same metric names and labels as Go.
- **Do the Node blocking lab here** (see below).
- **Done when:** failing endpoints are retried on schedule, signatures verify on the receiver, and Node metrics show up in the same Grafana dashboard.

### Phase 5: Ticket system (weeks 7-9)
- Events, ticket inventory, holds with expiry (expiry handled by a queue job), transactional purchase.
- Use row locks or conditional updates (`UPDATE ... WHERE remaining > 0`) so overselling is impossible.
- Payment webhook (mocked), idempotent handling of duplicate webhooks.
- **Done when:** a test fires 500 concurrent purchase requests at 100 tickets and exactly 100 succeed, with zero oversold and expired holds returned to inventory. Use the dashboard to find the p99 of the purchase endpoint under that load.

### Phase 6: Live scores with WebSockets (weeks 10-12)
- **Match simulator:** emits kickoff, goals, cards, subs, half-time and full-time for many matches at once, each event with a per-match `seq`. No external data feed needed.
- **Admin endpoint** to push a manual event, so you can also "enter live scores" by hand with curl.
- **Hub (`pkg/hub`):** clients subscribe to matches, one reader and one writer goroutine per connection, bounded send buffer per client, ping/pong heartbeats, cleanup on disconnect.
- **Slow consumers:** if a client's buffer fills, drop the client (or skip to latest state). Never block the broadcaster.
- **Resume:** client reconnects with `last_seq` and receives missed events from `match_events`, then continues live. No gaps, no duplicates.
- **Fan-out:** Redis pub/sub so two `live` instances both deliver every event.
- **Metrics:** active connections, messages/sec, send latency, drops. Add a WebSocket row to the dashboard.
- **Done when:**
  - A k6 test holds 10k concurrent connections receiving updates.
  - A killed connection resumes with zero missed or duplicated events.
  - A deliberately stalled client gets dropped and does not slow the others.
  - Two instances behind Redis both deliver every event.
- **Stretch:** emit a webhook (via the Node sender) on full-time.

### Phase 7: Betting with virtual coins (weeks 13-15)
- Virtual coins only. No real money or payments.
- **Ledger (`pkg/ledger`):** double-entry transfers, balances derived from entries, idempotency keys on every write.
- **Bet placement:** place a bet on a match outcome. Debit stake atomically, reject if balance is insufficient, reject if betting is closed for the match.
- **Settlement:** at full-time, enqueue one settlement job per match. The job pays winners and is safe to run twice.
- **Live odds:** simple odds that shift with match events, pushed over the Phase 6 hub.
- **Auth stand-in:** user identity comes from the `X-User-ID` dev middleware until Phase 9.
- **Done when:**
  - 1,000 concurrent bets against one account never overdraw it.
  - After a full load test, all ledger entries sum to zero.
  - Running settlement twice pays out once.
  - Odds updates reach connected clients in the Grafana latency graph.

### Phase 8: Log platform (weeks 16-18)
- Batched ingest endpoint, bounded channel between HTTP handlers and a batch writer, backpressure (return 429/503 when full).
- Postgres partitioned by time, retention job via the queue, basic search and aggregation.
- **Dogfood it:** ship access logs from your other services (route, status, duration, response size, timestamp) into this platform and build a "requests per day per endpoint" query on top. This gives you long-term history that Prometheus doesn't.
- **Done when:** you load test it, graph throughput and p99 latency, and can explain where the bottleneck is.
- **Stretch:** write a Node version of just the ingest endpoint and compare load-test numbers.

### Phase 9: Auth (week 19)
- API keys or JWT with refresh, basic roles (admin / member / read-only).
- Replace the `X-User-ID` dev middleware. Bets and balances belong to the authenticated user.
- **WebSocket auth:** validate the token on connect, reject unauthenticated upgrades, close connections when tokens expire.
- Apply middleware to existing route groups, add per-key rate limiting if time allows.
- Add `auth_failures_total` and per-API-key request count metrics.
- **Done when:** every non-health, non-metrics route requires auth, a user cannot read or bet from another user's account (tested), WebSocket connections without a valid token are refused, and existing load tests still pass with a key.

## Node blocking lab (do in Phase 4)

You said the hard part with Node is knowing something is blocking until it becomes a problem. Make it visible instead of guessing.

1. **Export event-loop lag** from the webhook service. `prom-client` default metrics include it, or use `perf_hooks.monitorEventLoopDelay()` directly. Graph p99 lag in Grafana.
2. **Deliberately break it.** Add a debug route that does each of these, and watch the lag graph:
   - `JSON.parse` on a 50 MB string
   - `crypto.pbkdf2Sync` / a big synchronous hash
   - A long `for` loop or a catastrophic regex
   - `fs.readFileSync` on a large file
3. **Fix each one** and re-measure: streams, `crypto.pbkdf2` (async, threadpool), `worker_threads`, chunking with `setImmediate`.
4. **Learn the tools:** `node --prof`, `clinic doctor` / `clinic flame`, and `--cpu-prof` with Chrome DevTools.
5. **Rule of thumb to write in your README:** if it's a `*Sync` call, a big parse, a big loop, or a regex on untrusted input, it blocks. If lag p99 goes above ~50-100 ms under load, something is blocking.

Write the findings in `docs/phase-4.md`. This is the most valuable doc in the repo for your stated weak spot.

## Go gotchas to watch for

- Always pass `context.Context` and respect cancellation in workers, DB calls and WebSocket handlers.
- Close what you open (`rows.Close()`, response bodies, WebSocket connections), and use `defer` carefully inside loops.
- Don't leak goroutines: every goroutine needs a way to stop. This matters most in the hub, where each connection has its own.
- Never write to a WebSocket from multiple goroutines. Funnel writes through one writer goroutine per connection.
- Never let the broadcaster block on a client. Use bounded channels with `select` and a `default` drop path.
- Use bounded channels and worker pools, not one goroutine per row.
- Run tests with `-race` in CI.
- Use `pprof` when something is slow instead of guessing. Mount it on a separate internal port.

## Working with AI

This is a learning project, so the AI scaffolds and explains but I write the implementation. The rules live in `CLAUDE.md` at the repo root, which Claude Code reads at the start of every session. In the Claude app, paste the same text into a Project's instructions.

**AI may**
- Create folders, `go.mod`, Dockerfiles, `docker-compose.yml`, Makefile, CI config
- Create empty files with package declarations and `// TODO` comments
- Define function and handler signatures with TODO bodies (return nil or a 501)
- Write config files (`prometheus.yml`, Grafana provisioning)
- Explain concepts, review my code, point out bugs, suggest approaches
- Write tests only when asked

**AI must not**
- Implement business logic, handlers, queries, queue internals or worker loops
- Fix my code directly (say what's wrong and why, and let me fix it)
- Add features or files beyond the current phase

**When I'm stuck**
- Hint first, then a snippet under about 10 lines only if I ask again
- Ask what I've tried before suggesting a solution
- Full implementations only when I explicitly say "write it for me"

**Habits**
- Update "Current phase" in `CLAUDE.md` at the start of each phase so nothing gets scaffolded ahead.
- Scaffolding prompt: "Set up the Phase 1 structure from plan.md. Empty handlers returning 501, TODO comments only, no logic."
- If it writes real code anyway: "Re-read CLAUDE.md, revert that, and give me a hint instead."

## Rules that keep this from dying

- **Timebox each phase.** If it slips, cut scope instead of extending the deadline.
- **Write the "done when" test first.**
- **No frontend.** Use curl, a Bruno/Postman collection, and `websocat` for WebSockets. Grafana is your UI.
- **One short doc per phase** in `/docs` with a diagram, a dashboard screenshot, and what you learned. This doubles as portfolio material.
- **Stretch goals go in `backlog.md`,** not in the current phase.
- **Commit at the end of every working session** so you never lose a good state.
- **Skipping is allowed.** Once the queue exists, Phases 3, 5, 6 and 8 are independent. The only hard dependencies are: Phase 7 needs 2 and 6, and Phase 9 comes last.

## Backlog (only after Phase 9)

- Rate limiter / API gateway (token bucket in Redis)
- URL shortener with click analytics
- Job scheduler with cron and priorities
- ClickHouse backend for the log platform
- OpenTelemetry tracing across Go and Node services
- Alerting rules in Prometheus (p99 over threshold, queue depth growing, error rate)
- SLOs for the main endpoints
- Server-Sent Events version of live scores, to compare with WebSockets
- Leaderboards (Redis sorted sets) for the betting app

## Progress tracker

- [ ] Phase 1: Foundation + observability
- [ ] Phase 2: Queue library
- [ ] Phase 3: Bulk import
- [ ] Phase 4: Webhook sender (Node) + blocking lab
- [ ] Phase 5: Ticket system
- [ ] Phase 6: Live scores (WebSockets)
- [ ] Phase 7: Betting (virtual coins)
- [ ] Phase 8: Log platform
- [ ] Phase 9: Auth