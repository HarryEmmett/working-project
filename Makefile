## Phase 1 targets. Fill these in as the corresponding pieces exist.

.PHONY: up down test lint load-test migrate

up:
	docker compose up --build -d

down:
	docker compose down

test:
	go test ./... # add -race once there's concurrent code to test

lint:
	go vet ./...

load-test: ## TODO: k6 run against services/api fake endpoints

migrate: ## TODO: golang-migrate up against the local postgres
