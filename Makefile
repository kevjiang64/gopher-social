include .env

MIGRATIONS_PATH=./cmd/migrate/migrations

.PHONY: migrate-create migrate-up migrate-down migrate-force migrate-version

## migrate-create name=<name>: Create a new migration file pair
migrate-create:
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

## migrate-up: Apply all pending migrations
migrate-up:
	@migrate -path $(MIGRATIONS_PATH) -database $(DB_ADDR) up

## migrate-down: Roll back the last migration (use steps=N for multiple)
migrate-down:
	@migrate -path $(MIGRATIONS_PATH) -database $(DB_ADDR) down $(filter-out $@,$(MAKECMDGOALS))

## migrate-force version=<N>: Force set the migration version (fix dirty state)
migrate-force:
	@migrate -path $(MIGRATIONS_PATH) -database $(DB_ADDR) force $(filter-out $@,$(MAKECMDGOALS))

## migrate-version: Print the current migration version
migrate-version:
	@migrate -path $(MIGRATIONS_PATH) -database $(DB_ADDR) version

## migrate-seed: Seed the database with test data
migrate-seed:
	@go run cmd/migrate/seed/main.go

%:
	@:
