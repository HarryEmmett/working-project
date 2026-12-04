## Phase 1 targets. Fill these in as the corresponding pieces exist.

.PHONY: up down test lint load-test migrate

up: ## TODO: docker compose up (build + start postgres, redis, prometheus, grafana, api)

down: ## TODO: docker compose down

test: ## TODO: go test ./... (add -race once there's concurrent code to test)

lint: ## TODO: go vet / golangci-lint

load-test: ## TODO: k6 run against services/api fake endpoints

migrate: ## TODO: golang-migrate up against the local postgres
