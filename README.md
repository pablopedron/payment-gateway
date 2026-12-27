# Payment Gateway

A Go backend for simulated payment processing. The goal is to learn how payment services handle requests, concurrent workers, retries, duplicate prevention and events.

> **Project status:** The initial HTTP service, health endpoint, PostgreSQL schema and payment repository are implemented. The repository is not connected to the HTTP API yet; payment processing is not implemented. This project uses fictional data and a mock payment provider. It does not process real payments, store real card numbers or connect to financial networks.

## Goals

- Accept and validate simulated payment requests through a REST API.
- Process payments asynchronously with bounded concurrent workers.
- Store payment state in PostgreSQL.
- Prevent duplicate payments with persistent idempotency keys.
- Use Redis for optional caching and rate limiting.
- Publish payment events through Kafka using a durable outbox.
- Deliver signed mock webhooks with retry limits.
- Measure behavior with unit, integration, concurrency and load tests.

## Planned technology

| Technology | Purpose |
| --- | --- |
| Go | HTTP service and concurrent workers |
| PostgreSQL | Durable payment state |
| Redis | Cache and rate limits |
| Kafka | Payment events |
| Docker Compose | Local services |
| Go testing | Unit, integration and race checks |
| GitHub Actions | Continuous integration |

## Architecture

```mermaid
flowchart LR
    Client[Demo client] --> API[Go REST API]
    API --> DB[(PostgreSQL)]
    API -. optional cache .-> Cache[(Redis)]
    DB --> Worker[Payment worker]
    Worker --> Provider[Mock provider]
    Worker --> DB
    DB --> Outbox[Outbox publisher]
    Outbox --> Kafka[Kafka]
    Kafka --> Webhook[Mock webhook worker]
    Webhook --> Local[Local demo receiver]
```

PostgreSQL will be the source of truth. Caching is optional and must not decide whether a payment is duplicated. The outbox will keep state changes and pending events consistent by storing them together in the database.

## Payment lifecycle

```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> PROCESSING
    PROCESSING --> SUCCEEDED
    PROCESSING --> FAILED
    SUCCEEDED --> [*]
    FAILED --> [*]
```

A worker will claim a pending payment, call the simulated provider, and save a validated status transition. A repeated request with the same idempotency key and payload will return the existing payment instead of creating a second one. A reused key with a different payload will be rejected.

Money will be represented in integer minor units, such as cents for EUR, to avoid floating-point rounding errors. Input amounts must be positive and within a safe range.

## Planned API

Only the health endpoint is implemented. Payment endpoints are design targets.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | /health | Check HTTP service liveness (implemented) |
| POST | /api/v1/payments | Request a simulated payment |
| GET | /api/v1/payments/{id} | Read payment status |

A future example request will contain an amount in minor units, currency and an internal reference. Real card numbers, CVVs and bank credentials are outside the scope.

## Development roadmap

- [x] Define project scope and architecture.
- [x] Initialize the Go module, HTTP API and health checks.
- [x] Add PostgreSQL repositories and migrations.
- [ ] Implement money validation and payment state transitions.
- [ ] Add API-key authentication and scoped access.
- [ ] Implement payment initiation and a mock provider.
- [ ] Add bounded concurrent workers.
- [ ] Prevent duplicate requests with persistence and idempotency.
- [ ] Add optional Redis support.
- [ ] Add Kafka events and a transactional outbox.
- [ ] Add local signed webhooks and bounded retries.
- [ ] Add integration, race and load tests.
- [ ] Configure Docker Compose and continuous integration.
- [ ] Finish setup instructions, API examples and a possible banking adapter.

## Local development

Use a current supported Go release (see [Go releases](https://go.dev/doc/devel/release)). The module currently requires Go 1.23 or newer and uses the lib/pq PostgreSQL driver for opt-in integration tests. The HTTP service still runs without a database.

```bash
go run ./cmd/gateway
```

In another terminal:

```bash
curl -i http://127.0.0.1:8081/health
```

The response is HTTP 200 with JSON `{"status":"ok"}`. This is a liveness check only: it does not verify a database, payment provider or other dependency. The server binds to loopback on port 8081, separate from the Java banking service's usual port 8080. It has request timeouts and a header size limit. Stop it with Ctrl+C.

```bash
go test ./...
go test -race ./...
go vet ./...
```

The HTTP handler lives in `internal/httpapi` and the executable entry point in `cmd/gateway`. The HTTP server and unit tests do not require Docker or a database. The demo uses only synthetic data and local test services.

### PostgreSQL persistence

`migrations/001_create_payments.sql` creates the payments table. It uses UUID identifiers, integer minor units, a positive amount constraint, three uppercase currency letters, a bounded reference, a constrained status and a database-generated timestamp. The next milestone will add domain-level currency and transition rules.

`internal/payment` defines the storage contract (`Create` and `Get`), and `internal/postgres` implements it with parameterized SQL and context cancellation. The repository accepts a `*sql.DB` or `*sql.Tx`. Creating a record returns the stored values with `RETURNING`; a missing record returns `payment.ErrNotFound`. This does not yet prevent repeated requests with different IDs; persistent idempotency is planned separately.

Use a disposable local PostgreSQL database (14 or newer) with a locally configured password and a dedicated database role. Do not use any real payment data. Set the standard PostgreSQL connection environment variables (`PGHOST`, `PGPORT`, `PGDATABASE`, `PGUSER`, `PGPASSWORD`) in your shell; do not commit them. For a new empty database, apply the first migration once:

```bash
psql -X -v ON_ERROR_STOP=1 --single-transaction -f migrations/001_create_payments.sql
```

This is a numbered SQL migration, not an automatic migration runner. Do not apply it repeatedly to the same database. Later migrations must have new version numbers.

For integration testing, set `GATEWAY_TEST_DATABASE_URL` to a connection URL for a disposable local test database with permission to create schemas. Use `sslmode=verify-full` for TLS connections; `sslmode=disable` is only suitable for a trusted loopback development database. The driver requires a network download on first use.

```bash
go mod download github.com/lib/pq
go test -tags=integration -v ./internal/postgres
```

The integration test creates an isolated schema inside a transaction, applies the migration, checks insertion and retrieval with synthetic data, checks a missing record and rejects a zero amount, then rolls back. Without the environment variable it skips the live database test. Unit tests use a stub SQL driver to check arguments, row mapping, errors and cancellation; they do not prove that PostgreSQL accepts the SQL. The HTTP API is intentionally unchanged until payment initiation is implemented.

## Related project

The [Digital Banking Platform](https://github.com/pablopedron/digital-banking-platform) project will model fictional bank accounts and transfers in Java. A future adapter may connect the demo systems; no integration is available yet.
