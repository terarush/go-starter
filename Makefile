.DEFAULT_GOAL := help

DOCKER_COMPOSE := docker compose

.PHONY: help
help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build-backend: ## Build Go binary
	go build -o main .

run-backend: ## Run Go server (needs .env in CWD)
	go run main.go

test-backend: ## Run all Go tests
	go test ./...

swagger: ## Regenerate Swagger docs
	swag init -d .,./modules/auth,./modules/users -o docs --parseDependency --parseInternal

docker-up: ## Start backend container (ruangtukar-backend)
	$(DOCKER_COMPOSE) build --no-cache && $(DOCKER_COMPOSE) up

docker-down: ## Stop all services
	$(DOCKER_COMPOSE) down

docker-up-d: ## Start backend container in background (ruangtukar-backend)
	$(DOCKER_COMPOSE) build --no-cache && $(DOCKER_COMPOSE) up -d

docker-logs: ## Follow logs
	$(DOCKER_COMPOSE) logs -f

deploy: ## Build & run backend+DB (background)
	$(DOCKER_COMPOSE) build --no-cache && $(DOCKER_COMPOSE) up -d
