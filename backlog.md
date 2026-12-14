# Backlog

Stretch goals and ideas that are not part of the current phase. See plan.md's
"Backlog (only after Phase 9)" section for the starter list.

## Backend gaps (after Phase 9)

Areas the main plan doesn't cover. None block the phases.

- Transactional outbox: write events in the same transaction as the state
  change, relay them separately. Cheapest if designed in during Phase 4/5;
  otherwise retrofit into tickets + webhook sender.
- Caching: cache-aside, invalidation, stampede protection (`singleflight`)
- DB performance: indexing, `EXPLAIN ANALYZE`, N+1, pool sizing,
  zero-downtime migrations (expand/contract)
- Log-based broker (Kafka / Redpanda / NATS): partitions, consumer groups,
  ordering, replay. Compare with the Postgres queue.
- Real deployment: secrets, TLS, zero-downtime deploys, rollbacks
- API design: cursor pagination, consistent error format, validation, OpenAPI
- Outbound resilience: client timeouts, retries with jitter, circuit breakers
- Object storage: presigned S3/MinIO uploads for bulk import
- Service-to-service: gRPC or typed internal HTTP clients
- Security beyond auth: OWASP basics, CORS, request body limits
- Read replicas and replication lag
