# banking

A small banking service written in Go. It exposes a REST API to create accounts and post transactions against them, keeps money values exact with `shopspring/decimal`, and blocks debits that would overdraw an account.

The original specification is in [`Tech Case.pdf`](Tech%20Case.pdf).

## Stack

- Go 1.26
- [chi](https://github.com/go-chi/chi) router
- [GORM](https://gorm.io) (generics API and `gorm.io/cli/gorm` field helpers) on PostgreSQL 16
- `shopspring/decimal` for money
- `log/slog` behind a thin logging wrapper
- Tests: `go-sqlmock` for the repositories, `testcontainers-go` for the integration tests

## Quick start

Requirements: Go 1.26+, and Docker (Colima works) for the local database and the integration tests.

```bash
# 1. Start PostgreSQL (postgres:16-alpine, database "banking", postgres/postgres on :5432)
make -C development-environment up-postgres

# 2. Configure the environment
cp .env_example .env

# 3. Run the API on :8080
go run .
```

On startup the service creates the schema with `AutoMigrate` and seeds the operation types, so no manual migration step is needed.

### Running with the `run` script

The `run` script at the repository root builds and runs the service as a container in one step:

1. `make all`: cleans, regenerates the GORM field helpers, builds the `linux/amd64` binary and regenerates `docs/swagger.json`.
2. `docker buildx build`: builds the image for `linux/amd64` and `linux/arm64`, tagged `banking:0.1` and `banking:latest`.
3. `docker run`: starts `banking:latest` as a container named `banking`, in the foreground on port `8080`.

Requirements: the Docker CLI with the `buildx` plugin, plus everything `make all` needs (Go, the `gorm` CLI and `swag` on `PATH`; `make install-dependencies` installs `swag`). The database is not started by the script, so start PostgreSQL first.

The container does not read the `.env` file in the repository. Pass the configuration with `--env-file`. Inside the container `localhost` is the container itself, so point `DB_HOST` at the host, where the development Postgres publishes `:5432`:

```bash
# 1. Start PostgreSQL
make -C development-environment up-postgres

# 2. Create the env file for the container from the example
cp .env_run_example .env_run

# 3. Build and run the API on :8080
./run --env-file .env_run
```

`.env_run_example` is a ready-to-use env file for the container: it points `DB_HOST` at `host.docker.internal` and uses the credentials and database of the development Postgres (`postgres`/`postgres`, `banking` on `:5432`). Edit `.env_run` to change them, or add any other variable from [Configuration](#configuration), such as `DEBUG=true`. The format is the one `docker run --env-file` expects: one `KEY=VALUE` per line, no quotes and no `export`.

| Option                 | Description                                                                                     |
|------------------------|-------------------------------------------------------------------------------------------------|
| `-e`, `--env-file FILE` | Passes the variables in `FILE` to the container. `DEBUG` defaults to `false` unless `FILE` sets it |
| `-h`, `--help`         | Shows the usage and exits                                                                       |

| Exit code | Meaning                                                   |
|-----------|-----------------------------------------------------------|
| `0`       | Success                                                   |
| `10`      | `docker` is not installed or not on `PATH`                |
| `11`      | The `docker buildx` plugin is not available               |
| `12`      | Invalid argument                                          |
| `13`      | The env file does not exist or is not readable            |
| other     | Comes from the failing `make` or `docker` command         |

### Running everything in Docker

`development-environment/docker-compose.yaml` also defines an `application` service that runs the API next to Postgres. Its image copies a prebuilt `application` binary, so build it first:

```bash
make build                          # linux/amd64 static binary at ./application
make -C development-environment up  # starts postgres + application
```

`make build` cross-compiles for `linux/amd64`, so the resulting binary is meant for the container, not for running directly on macOS. Use `go run .` or `go build -o application .` for a native build.

Other targets of the development environment: `make -C development-environment up-postgres | down | restart | logs | ps`.

## Configuration

Settings come from environment variables. A `.env` file in the working directory is loaded automatically (see `.env_example`).

| Variable       | Description                                            | Default             |
|----------------|--------------------------------------------------------|---------------------|
| `DEBUG`        | Enables debug logs and logs every SQL statement        | `false`             |
| `DB_HOST`      | PostgreSQL host                                        | `localhost`         |
| `DB_PORT`      | PostgreSQL port                                        | `5432`              |
| `DB_USER`      | PostgreSQL user                                        | `postgres`          |
| `DB_PASSWORD`  | PostgreSQL password                                    | empty               |
| `DB_NAME`      | Database name                                          | empty               |
| `DB_SSL`       | Uses `sslmode=require` when `true`                     | `false`             |
| `DB_TIME_ZONE` | Time zone of the database session                      | `America/Sao_Paulo` |

## API

The service listens on port `8080`. Errors are returned as `{"error": "..."}`. The OpenAPI description generated from the handler annotations is in [`docs/swagger.json`](docs/swagger.json) (it is a file only; no route serves it).

### `POST /accounts`

Creates an account for a CPF (11 digits) or a CNPJ (14 characters, including the new alphanumeric format). The number may be masked; it is normalized (mask removed, uppercased) and its check digits are validated.

```bash
curl -i -X POST localhost:8080/accounts \
  -H 'Content-Type: application/json' \
  -d '{"document_number": "123.456.789-09"}'
```

```json
{"account_id": 1, "document_number": "12345678909"}
```

| Status | When                                                                         |
|--------|------------------------------------------------------------------------------|
| 201    | Created. The `Location` header points to `/accounts/{id}`                    |
| 400    | Invalid body, invalid document number, or document number already registered |
| 500    | Unexpected error                                                             |

### `GET /accounts/{id}`

```bash
curl -i localhost:8080/accounts/1
```

```json
{"account_id": 1, "document_number": "12345678909"}
```

| Status | When                            |
|--------|---------------------------------|
| 200    | Account found                   |
| 204    | No account with this ID         |
| 400    | The ID is not a positive number |
| 500    | Unexpected error                |

### `POST /transactions`

Posts a transaction against an account. Send the amount as a positive value: the service stores it negative for debit operation types and positive for credit ones.

```bash
curl -i -X POST localhost:8080/transactions \
  -H 'Content-Type: application/json' \
  -d '{"account_id": 1, "operation_type_id": 4, "amount": 123.45}'
```

```json
{"transaction_id": 1, "account_id": 1, "operation_type_id": 4, "amount": 123.45}
```

| Status | When                                                                  |
|--------|-----------------------------------------------------------------------|
| 201    | Created                                                               |
| 400    | Invalid body, account not found, or operation type not found          |
| 422    | Debit larger than the account balance                                 |
| 500    | Unexpected error                                                      |

### Operation types

Operation types are fixed and seeded on every startup with stable IDs, which clients use in `operation_type_id`:

| ID | Description                | Kind   |
|----|----------------------------|--------|
| 1  | Normal Purchase            | debit  |
| 2  | Purchase with installments | debit  |
| 3  | Withdrawal                 | debit  |
| 4  | Credit Voucher             | credit |

## Design notes

- **Layered architecture.** `src/domain` holds the models, repository interfaces and use cases (business rules and domain errors); `src/application` holds the chi controllers and the router that wires repository → use case → controller by hand; `src/infra` holds the GORM repositories, configuration, database setup, logging and HTTP response helpers. `main.go` only loads the configuration, initializes the database and serves the router.
- **Balance is derived, not stored.** Amounts are stored signed and the balance is `SUM(amount)` over the account's transactions.
- **Overdraft protection.** Inside a database transaction, the account row is locked with `SELECT ... FOR UPDATE` before the balance is checked on a debit, so concurrent debits on the same account run one after the other and cannot overdraw it.
- **Transactions through the context.** The transactor stores the open GORM transaction in the `context.Context`; repositories pick it up from there, and nested calls join the same transaction.
- **Soft delete.** All entities embed `gorm.Model`. The document number is unique only among accounts that are not deleted (partial unique index), and foreign keys from transactions use `ON DELETE RESTRICT`.
- **DTOs at the edge.** Handlers return response DTOs, never the GORM entities.

## Project layout

```text
.
├── main.go                      # entry point
├── src
│   ├── application
│   │   ├── controller           # HTTP handlers (with swaggo annotations)
│   │   └── router               # dependency wiring and route mounting
│   ├── domain
│   │   ├── model                # GORM entities and request/response DTOs
│   │   ├── repository           # repository and transactor interfaces
│   │   └── usecase              # business rules and domain errors
│   └── infra
│       ├── persistence          # GORM repositories and transactor
│       │   └── generated        # gorm-cli output (do not edit)
│       └── shared               # config, db, logging, web helpers
├── test                         # tests, mirroring the src tree
├── docs/swagger.json            # generated OpenAPI description
├── development-environment      # docker compose for Postgres and the app
└── Dockerfile                   # runtime image for the prebuilt binary
```

## Development

```bash
make help                  # list documented targets
make install-dependencies  # install go-acc and swag
make gen                   # regenerate GORM field helpers (needs the gorm CLI); run after changing a model
make swag                  # regenerate docs/swagger.json after changing an endpoint
make all                   # clean + gen + build + swag
```

## Tests

Tests live in `test/`, mirroring `src/`. They are external `<pkg>_test` packages and mostly table-driven. Repository tests assert the exact SQL GORM produces using `go-sqlmock`.

```bash
make test               # unit tests with coverage into coverage.txt (needs go-acc)
make cover              # open the HTML coverage report
make test-integration   # integration tests (needs Docker)

# A single test
go test ./test/domain/usecase/ -run TestAccountUsecaseCreateDocumentValidation
```

The integration tests use the `integration` build tag. They start a throwaway `postgres:16-alpine` container through testcontainers-go on a random port, so the only requirement is a running Docker daemon. They include a concurrency test for the overdraft protection.
