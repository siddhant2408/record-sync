# Record Sync Architecture

This repository implements a focused internal-to-external record sync execution engine.

## Scope

Implemented:
- Record-by-record processing.
- Per-record serialized execution with request coalescing.
- CRUD (`create`, `update`, `delete`) execution to CRM adapters.
- Provider payload transformation.
- Per-provider rate limiting.
- Retry classification (`retryable` vs `non-retryable`) with capped exponential backoff + jitter.
- Terminal failures after retry exhaustion are logged by worker.
- DI container wiring.

Out of scope:
- External-to-internal sync.
- Durable infrastructure (queue/topic, version store, idempotency DB).

## Architecture Overview

Ingress -> Dispatcher -> Worker Pool -> Rate Limit Wait -> CRM Adapter

- Dispatcher groups by `record_id` and guarantees one in-flight event per record.
- If a record is already running, dispatcher keeps only one pending event (latest wins).
- Workers read events, validate them, wait on provider limiter, transform payload, and run CRUD call.

## Design Decisions

### 1) Request Coalescing with Single Pending Slot

Why:
- Prevents unbounded backlog per hot record.
- Keeps only the most recent update for that record while one request is active.

Trade-off:
- Intermediate updates for the same record can be dropped by design.
- This is acceptable when latest-state sync is preferred over replaying every mutation.

### 2) Structured Ordering by Record Instead of Version Store

Decision:
- Enforce ordering structurally in dispatcher (per-record serialization) instead of a centralized version store.

Why:
- Lower complexity for this scoped implementation.
- Eliminates read/write path to an external version database in the hot path.

Trade-off:
- Works well in a single-process/in-memory boundary.
- For distributed multi-node execution, you would typically add a partitioned transport plus durable ordering/idempotency metadata.

### 3) Record-ID Based Partitioning Model

Current implementation:
- `record_id` is the partition key in dispatcher state map.

Why:
- All events for the same record route through the same in-memory state machine.
- Gives deterministic per-record ordering and coalescing behavior.

How this generalizes:
- In production, this maps naturally to broker partition keys (`record_id`) to keep per-record order across workers.

### 4) Single Limiter Implementation

- `internal/ratelimit` contains the only runtime limiter implementation.
- `internal/repository` only fetches numeric provider limits; it does not implement throttling.

## Method Guide (Major Methods)

- `dispatcher.New`: builds per-record dispatcher state.
- `dispatcher.Submit`: enqueues or coalesces by `record_id`.
- `dispatcher.Done`: advances pending event or clears record state.
- `worker.New`: wires worker runtime dependencies.
- `worker.Start`: launches worker goroutines.
- `processor.Handle`: validates, rate-limits, transforms, executes CRUD.
- `processor.Handle`: validates, classifies errors, retries retryable failures, returns terminal errors.
- `retry.Execute`: retries a function with exponential backoff + jitter based on retryable classification.
- `validation.Validate`: validates required event fields and allowed actions.
- `repository.GetLimit`: fetches and validates provider limit.
- `ratelimit.Wait`: blocks until provider token is available.
- `crm.DefaultAdapter.Transform/Create/Update/Delete`: provider payload mapping + CRUD behavior.

## Project Layout

- `container/`: DI container and wiring.
- `cmd/server/`: service entrypoint.
- `internal/dispatcher/`: per-record ordering and coalescing.
- `internal/worker/`: orchestration path.
- `internal/ingress/`: HTTP ingress API (`/health`, `/sync`).
- `internal/validation/`: event validation.
- `internal/repository/`: provider limit fetch abstraction.
- `internal/ratelimit/`: token bucket limiter.
- `internal/retry/`: retry execution package (`Execute`).
- `internal/crm/`: adapter interface + `DefaultAdapter`.
- `integration/`: integration tests.
- `DESIGN.md`: deeper design rationale.

## Run

```bash
go mod tidy
go run cmd/server/main.go
```

Service listens on `:8080`.

Health check:

```bash
curl -s http://localhost:8080/health
```

Submit a sync request:

```bash
curl -s -X POST http://localhost:8080/sync \
  -H 'Content-Type: application/json' \
  -d '{
    "record_id":"rec-1",
    "provider":"salesforce",
    "action":"create",
    "payload":{"name":"test","email":"test@example.com"}
  }'
```

Request Coalesce Demo:

1. Create a record first:

```bash
curl -s -X POST http://localhost:8080/sync \
  -H 'Content-Type: application/json' \
  -d '{
    "record_id":"demo",
    "provider":"salesforce",
    "action":"create",
    "payload":{"name":"Initial User","email":"initial@example.com"}
  }'
```

2. Run the script to fire many update events quickly:

```bash
chmod +x fire_updates.sh
./fire_updates.sh
```

## Test

```bash
go test ./...
```
