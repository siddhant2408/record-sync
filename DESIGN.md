# Design Notes

## Problem Slice Chosen

Implement the execution core for internal-to-external record synchronization:
- per-record ordering,
- request coalescing,
- retry classification + retry handling,
- action validation,
- provider transformation,
- provider rate limiting,
- provider CRUD execution.

## Key Assumptions

- Sync semantics are latest-state oriented for a record.
- Each event contains `record_id`, `provider`, and `action`.
- Payload already represents base schema for create/update.
- This implementation is single-process and memory-resident.

## Why This Ordering Model

### Structural Ordering (Chosen)

Approach:
- Use a `record_id -> state` map in dispatcher.
- Maintain one in-flight request per record.
- Maintain one pending request per record for coalescing.

Why:
- Deterministic per-record ordering without extra storage calls.
- Simple failure surface for a scoped exercise.
- Good fit for very high write skew where a few records are hot.

### Version Store (Alternative Not Chosen Here)

Approach:
- Persist every event/version to external store and decide apply order from durable version history.

Benefits:
- Better recovery/replay guarantees.
- Easier global reconciliation across distributed workers.

Costs:
- Higher operational complexity.
- More latency and storage pressure in hot path.

Decision rationale:
- For this assignment’s scoped implementation, structural ordering is the better complexity/performance trade-off.

## Request Coalescing Decision

Mechanism:
- If record is busy, incoming event replaces existing pending event for that record.

Benefits:
- Bounded memory per record.
- Less churn to external APIs.
- Keeps system focused on latest state.

Trade-off:
- Intermediate updates are intentionally dropped.
- Not suitable if exact replay of every intermediate mutation is required.

## Record-ID Based Partitioning

Current local model:
- Dispatcher partitions by `record_id` in memory.

Distributed extension:
- Use `record_id` as broker partition key so all same-record events remain ordered within one partition consumer path.

## Error Handling Strategy

- Classify failures into retryable vs non-retryable.
- Retry retryable provider failures with capped exponential backoff and jitter.
- Fail fast for non-retryable failures.
- If retries are exhausted, return terminal error and log it in worker.

## Method-Level Responsibilities

- `container.New`: compose all runtime dependencies.
- `container.buildProviders`: build per-provider adapter + limiter.
- `dispatcher.New`: initialize dispatch state.
- `dispatcher.Submit`: enforce per-record single in-flight + pending-slot coalescing.
- `dispatcher.Done`: release current record lock and emit pending event if present.
- `worker.Start`: start worker goroutines.
- `processor.Handle`: validate event, classify errors, retry transient failures, execute provider CRUD.
- `retry.Execute`: run retry loop with exponential backoff + jitter around one attempt function.
- `validation.Validate`: enforce event envelope and allowed actions.
- `repository.GetLimit`: retrieve and validate positive per-provider limit.
- `ratelimit.Wait`: throttle call path.
- `crm.DefaultAdapter.Transform`: map base payload to provider payload.
- `crm.DefaultAdapter.Create/Update/Delete`: execute provider-side state mutation.

## Current Limitations

- No durability for events/state.
- No DLQ strategy (terminal failures are logged only).
- No idempotency keys.
- No horizontal partition rebalancing logic.

## Run / Test

- Run: `go run cmd/server/main.go`
- All tests: `go test ./...`
- Integration tests: `go test ./integration/...`
