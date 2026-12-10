# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A small Go banking service (tech case, spec in `Tech Case.pdf`): REST API to create accounts and post transactions against them. Stack: Go 1.26, chi router, GORM (generics API + `gorm.io/cli/gorm` field helpers) on PostgreSQL, `shopspring/decimal` for money, `log/slog` behind a thin wrapper.

## Commands

```bash
make help                  # list documented targets (default goal); test, cover, swag, build-image, update-modules, install-dependencies have no `##` help text so they are not listed
make all                   # clean + gen + build + swag
make install-dependencies  # go install go-acc and swag (needed by `make test` and `make swag`)
make gen                   # regenerate GORM field helpers into src/infra/persistence/generated (needs the `gorm` CLI on PATH)
make build                 # static linux/amd64 binary ./application for the Docker image (not runnable on macOS; use `go build -o application .` for a native one)
make build-image           # docker buildx build for linux/amd64 + linux/arm64, tagged banking:0.1 and banking:latest (same as ./run, without running it)
make test                  # unit tests via go-acc -> coverage.txt (main.go and *_mock.go filtered out); `make cover` opens the HTML report
make test-integration      # go test -tags integration -count=1 -v ./...  (needs Docker; testcontainers starts Postgres)
make swag                  # regenerate docs/swagger.json from the swaggo annotations on the controller handlers

# Single test
go test ./test/domain/usecase/ -run TestAccountUsecaseCreateDocumentValidation
go test -tags integration -count=1 ./test/domain/usecase/ -run <TestName>

# Coverage of the production code (-coverpkg also counts cross-package coverage)
go test ./... -coverpkg=.,./src/... -coverprofile=coverage.txt && go tool cover -func=coverage.txt | tail -1

# Local environment (docker compose in development-environment/)
make -C development-environment up-postgres   # only Postgres (postgres:16-alpine, db "banking", postgres/postgres on :5432)
make -C development-environment up            # Postgres + the `application` container (copies the prebuilt binary: run `make build` first)
make -C development-environment down | clean | restart | logs | ps   # clean and restart (= down clean up) also remove the locally built image

# Run the API on :8080
go run .

# Build (make all + multi-arch docker buildx) and run the API as the `banking` container on :8080
cp .env_run_example .env_run && ./run --env-file .env_run
```

Config comes from env vars, auto-loaded from `.env` via `godotenv/autoload` (copy `.env_example`): `DEBUG`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSL`, `DB_TIME_ZONE` (default `America/Sao_Paulo`). `DEBUG=true` turns on debug logs and logs every SQL statement.

The container started by `./run` does not read `.env`: it gets its config only through `--env-file`. `.env_run_example` is the template for that file (`DB_HOST=host.docker.internal`, so the container reaches the development Postgres published on the host; credentials and database match it). The script passes `--add-host=host.docker.internal:host-gateway`, so that host name also resolves on Linux. The script does not start Postgres, and `DEBUG` defaults to `false` unless the env file sets it. It runs `docker run --name banking` without `--rm`, so a second run fails until the old container is removed (`docker rm banking`).

## Architecture

Layered / clean-architecture layout under `src/`, wired by hand in `src/application/router` (repository → usecase → controller, then mounted on chi at `/accounts` and `/transactions`); `main.go` only loads config, initializes the DB and serves `router.New` on :8080:

- `domain/model` — GORM entities (embed `gorm.Model`, so soft delete everywhere) plus request DTOs (`Create*Request`) and response DTOs (`Response*`). Handlers return the response DTOs, never the GORM entities. The `validate:"required"` tags on request DTOs are not enforced: no validator is wired, so checks live in the handlers and usecases. Schema constraints live in struct tags: partial unique index on `accounts.doc_number WHERE deleted_at IS NULL`, CHECK constraint on `operation_types.type`, FKs with `ON DELETE RESTRICT` from transactions.
- `domain/repository` — repository interfaces, `ErrNotFound`, and the `Transactor` interface. Not-found is not uniform: `AccountRepository.FindByID*` return `ErrNotFound`, while `OperationTypeRepository.GetById` returns `nil, nil` and the usecase turns that into `ErrOperationTypeNotFound`.
- `domain/usecase` — business rules and domain errors (`ErrAccountNotFound`, `ErrNotEnoughCredit`, …). Controllers map these errors to HTTP status codes with `errors.Is`, so a new domain error usually needs a matching branch in the controller.
- `application/controller` — chi handlers; each controller exposes `Routes()`. Handlers carry swaggo annotations (`@Summary`, `@Router`, …): update them and rerun `make swag` when an endpoint changes. `docs/swagger.json` is only a generated file; no route serves it. `GET /accounts/{id}` answers 204 (not 404) for a missing account.
- `infra/shared/web` — `WriteJsonResponse` / `WriteErrorResponse`, which handlers use to write responses. Errors go out as `{"error": "..."}` (`infra/shared/model.ResponseError`).
- `infra/persistence` — GORM implementations of the repositories. `generated/` is gorm-cli output (committed, `DO NOT EDIT`): rerun `make gen` after changing a model.
- `infra/shared` — `config` (package-level vars filled from env), `db` (connect, `AutoMigrate`, seed), `logging`.

Key cross-cutting behaviors:

- **Transactions via context.** `persistence.NewTransactor().WithinTransaction` stores the `*gorm.DB` tx in the context; nested calls join the open tx. Every repository method must obtain its DB through `dbFrom(ctx, r.db)` or it will silently run outside the transaction.
- **Balance is derived, not stored.** Transaction amounts are stored signed (debit operation types negative, credit positive — see `formatAmount`), and the balance is `SUM(amount)` over the account's transactions.
- **Overdraft protection.** `TransactionUsecase.Create` locks the account row with `SELECT ... FOR UPDATE` (`GetByIdForUpdate`) inside the transaction before checking the balance on debits, so concurrent debits on one account serialize. The integration test exercises this concurrency.
- **Schema and seed on startup.** `db.Initialize` runs `AutoMigrate` (no migration files) and upserts the four fixed operation types (IDs 1–4, clients reference them by ID), then resets the Postgres sequence.
- **Document validation.** Accounts are keyed by a CPF (11 digits) or CNPJ (14 chars, including the new alphanumeric CNPJ format); input is normalized (mask removed, uppercased) and check digits validated in `usecase/document_helper.go`.
- `Transaction.OperationTypeId`/`AccountId` are filled by GORM from the `Account`/`OperationType` relation pointers on create; set the relations, not the IDs.

## Tests

- Tests live in `test/`, mirroring the `src/` tree (`src/domain/usecase` → `test/domain/usecase`). Coverage still counts toward `src` because `go-acc` (and the `-coverpkg` command above) instrument every package, not just the one under test. Each is an external `<pkg>_test` package, so tests use only exported API: no white-box tests. Table-driven.
- `test/stub` holds the shared in-memory doubles for the repository interfaces and `Transactor`.
- Repository and `db.InitializeWith` tests run GORM's PostgreSQL dialect on `go-sqlmock` and assert the exact SQL.
- Integration tests (`test/domain/usecase/transaction_usecase_integration_test.go`) use the `integration` build tag. The package's single `TestMain` (`main_test.go`) calls `setupIntegrationEnv`: a no-op without the tag (`integration_env_test.go`), and under the tag (`integration_env_integration_test.go`) it starts a throwaway `postgres:16-alpine` container through testcontainers-go on a random port, points `config` at it and terminates it after the run. Only a Docker daemon is needed (Colima works out of the box). Each test drops/recreates the database `account_integration_test` in that container through `db.Initialize`.
