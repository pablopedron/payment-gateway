# Payment Gateway

A Go backend for simulated payment processing. The goal is to learn how payment services handle requests, concurrent workers, retries, duplicate prevention and events.

> **Project status:** The initial HTTP service and health endpoint are implemented. Payment processing and persistence are not implemented yet. This project uses fictional data and a mock payment provider. It does not process real payments, store real card numbers or connect to financial networks.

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
- [ ] Add PostgreSQL repositories and migrations.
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

Use a current supported Go release (see [Go releases](https://go.dev/doc/devel/release)). The module currently requires Go 1.23 or newer and has no external dependencies.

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

The HTTP handler lives in `internal/httpapi` and the executable entry point in `cmd/gateway`. The current milestone does not require Docker or a database. The future demo will use only synthetic data and local test services.

## Related project

The [Digital Banking Platform](https://github.com/pablopedron/digital-banking-platform) project will model fictional bank accounts and transfers in Java. A future adapter may connect the demo systems; no integration is available yet.
