COMPOSE := docker compose -f docker-compose.yaml

.DEFAULT_GOAL := help
.PHONY: help up down restart logs ps

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

up: ## Start the development containers in the background
	$(COMPOSE) up -d

down: ## Stop and remove the development containers
	$(COMPOSE) down

restart: ## Stop, remove and start the development containers again
	$(MAKE) down
	$(MAKE) up

logs: ## Follow the container logs
	$(COMPOSE) logs -f

ps: ## List the development containers
	$(COMPOSE) ps
