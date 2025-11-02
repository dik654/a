# Queue layer overview

The queue packages are split into infrastructure (core), business services, and database access so that each concern remains isolated.

```
internal/queue/
  application/  # routers and orchestration helpers (executor/inspector/finalizer)
  core/         # worker loops (sender, task, hydration)
  service/      # state machine and queue orchestration
  repository/   # SQL helpers for queue tables
  models/       # DTOs / enums
  config/       # queue-related configuration structs
```

## Implementation checklist

1. **Core**
   - Covers SenderWorker, TaskWorker, the hydration loop, and listener registry.
   - Every goroutine must watch `context.Context` for graceful shutdown.
   - Use the shared executor / inspector / finalizer routers supplied by AppContext.

2. **Service**
   - Encapsulates READY -> PENDING -> WAIT_CONFIRM -> DONE transitions.
   - Groups business rules with repository helpers inside transactions.
   - Depends only on injected routers; never call `plugin.Get` directly.

3. **Repository**
   - Provides SQL helpers that operate on queue tables.
   - Each helper should accept `context.Context`, `*sql.Tx` or `*sql.DB`, DTOs, and return `error`.

4. **Config & AppContext wiring**
   - Keep retry/backoff knobs in config.
   - `AppContext` should construct the executor / inspector / finalizer routers and pass them into core/service layers.

## Testing strategy

- **Unit tests**: exercise the service layer with mocked repositories/routers to validate state transitions.
- **Integration tests**: combine in-memory DB and stub RPC/finalizer to exercise end-to-end flows (sender -> worker -> finalizer).
- **Regression checks**: run `go test ./...` and `go build ./internal/...` after refactors to ensure no behavioural regressions.
