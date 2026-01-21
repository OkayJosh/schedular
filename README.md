# Schedular

Schedular is a lightweight Go service for managing connectors, schedules, and executions in a single process. It exposes HTTP endpoints via Gin that wire together connector catalogs, in-memory repositories, and an authentication stub so you can experiment with scheduling scenarios locally.

## Getting started

1. Install Go 1.23+ (the project specifies toolchain go1.24.10).
2. Clone the repository and run `go mod download` to install dependencies.
3. Launch the service with:

```sh
PORT=8080 go run ./cmd/schedular
```

The server loads `schedular.yaml` from the repository root unless you change the path in `cmd/schedular/main.go`.

## Development notes

- Business logic lives under `internal/application` (connector, schedule, execution, auth).
- The HTTP adapter and registry live under `internal/adapters`.
- In-memory repositories keep the sample data in `internal/adapters/persistence`.

## Documentation

Additional context is available in `docs/`, including `api-providers.md` for supported connectors and `framework-selection.md` for architectural decisions.

## Configuration

- `schedular.yaml` drives the connectors and schedules. Edit it to customize available resources before running the server.
- The demo auth service seeds a default user in `cmd/schedular/main.go`.
- Set `DATABASE_URL` to enable the Postgres + GORM repositories; otherwise the service uses in-memory storage.

## Migrations

Run migrations before starting the server in Postgres mode:

```sh
DATABASE_URL=postgres://user:pass@localhost:5432/schedular?sslmode=disable \
  go run ./cmd/migrate up
```

Common commands:

```sh
DATABASE_URL=postgres://user:pass@localhost:5432/schedular?sslmode=disable \
  go run ./cmd/migrate status
DATABASE_URL=postgres://user:pass@localhost:5432/schedular?sslmode=disable \
  go run ./cmd/migrate down
```
