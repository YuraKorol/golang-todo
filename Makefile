include .env
export

export PROJECT_ROOT=$(shell pwd)
POSTGRES_CONNECTION ?= postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@todo-db-postgres:5432/${POSTGRES_DB}?sslmode=disable

env-up:
	docker-compose up -d todo-db-postgres

env-down:
	docker-compose down todo-db-postgres

env-cleanup:
	@read -p "Do you want clean all volumes files environments? Danger for lost data. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker-compose down todo-db-postgres && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Files of environments cleaned!"; \
	else \
		echo "Clean of environments is cancelled!"; \
	fi

create-migrate:
	@if [ -z "$(seq)" ]; then \
		echo "Enter parameter 'seq'. Example: make pg-migrate seq=init"; \
		exit 1; \
	fi; \
	docker-compose run --rm todo-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Enter parameter 'action'. Example: make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker-compose run --rm todo-postgres-migrate \
		-path /migrations \
		-database ${POSTGRES_CONNECTION} \
		"${action}"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

start:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/log && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todo/main.go