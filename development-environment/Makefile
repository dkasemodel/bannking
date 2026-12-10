COMPOSE := docker compose -f docker-compose.yaml

.DEFAULT_GOAL := help
.PHONY: help up up-postgres down restart logs ps clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

up: ## Start the development containers in the background
	$(COMPOSE) up -d

up-postgres: ## Start only the postgres container in the background
	$(COMPOSE) up -d postgres

down: ## Stop and remove the development containers
	$(COMPOSE) down

clean: ## Stop and remove the development containers and the application image built from the Dockerfile
	$(COMPOSE) down --rmi local --remove-orphans

restart: down clean up ## Stop, remove and start the development containers again

logs: ## Follow the container logs
	$(COMPOSE) logs -f

ps: ## List the development containers
	$(COMPOSE) ps
