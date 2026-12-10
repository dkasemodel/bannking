BINARY        := application
MODEL_DIR     := ./src/domain/model
GENERATED_DIR := ./src/infra/persistence/generated
COVERAGE_FILE := coverage.txt

.DEFAULT_GOAL := help
.PHONY: help all clean gen build test test-integration

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

clean: ## Remove the binary and the GORM generated code
	rm -f $(BINARY)
	rm -f $(COVERAGE_FILE)
	rm -rf $(GENERATED_DIR)

gen: ## Generate GORM field helpers with gorm-cli
	gorm gen -i $(MODEL_DIR) -o $(GENERATED_DIR)

build: ## Build the application binary
	# go build -o $(BINARY) .
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -ldflags="-w -s" -o $(BINARY)

test-integration: ## Run integration tests (needs Docker: starts a throwaway Postgres container)
	go test -tags integration -count=1 -v ./...

update-modules:
	go mod tidy

swag:
	swag init --pd --ot=json

test:
	go-acc --covermode=set -o $(COVERAGE_FILE) ./...
	grep -v -E "main.go|_mock.go" coverage.txt > filtered_coverage.txt
	mv filtered_coverage.txt $(COVERAGE_FILE)

cover:
	go tool cover -html coverage.txt

install-dependencies:
	go install github.com/ory/go-acc@latest
	go install github.com/swaggo/swag/cmd/swag@latest

build-image:
	docker buildx build --platform linux/amd64,linux/arm64 -t banking:0.1 -t banking:latest .

all: clean gen build swag ## Clean, regenerate GORM code build ans swag
