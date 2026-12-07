BINARY        := application
MODEL_DIR     := ./src/domain/model
GENERATED_DIR := ./src/infra/persistence/generated

.DEFAULT_GOAL := help
.PHONY: help all clean gen build test test-integration

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

clean: ## Remove the binary and the GORM generated code
	rm -f $(BINARY)
	rm -rf $(GENERATED_DIR)

gen: ## Generate GORM field helpers with gorm-cli
	gorm gen -i $(MODEL_DIR) -o $(GENERATED_DIR)

build: ## Build the application binary
	go build -o $(BINARY) .

test: ## Run all unit tests
	go test ./... -coverpkg=./... -coverprofile=c.out && go tool cover -func=c.out | tail -1

test-integration: ## Run integration tests (needs the docker-compose Postgres running)
	go test -tags integration -count=1 -v ./...

update-modules:
	go mod tidy

all: clean gen build ## Clean, regenerate GORM code and build
