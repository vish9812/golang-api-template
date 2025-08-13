# Load environment variables from server/dev.env
include server/dev.env
export

# Variables
DB_MIGRATION_PATH := ./server/internal/infrastructure/internal/repository/internal/migrations
DB_GEN_MODELS_PATH := ./server/internal/infrastructure/internal/repository/internal/gen_jet
SERVER_BUILD_OUTPUT := ./server/bin/server
SERVER_STATIC_DIR := ./server/static
SERVER_DIR := ./server
WEB_DIR := ./web

# Default target
.DEFAULT_GOAL := help

# Help target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  Server tasks:"
	@echo "    postgres-up      - Start a postgres container and create the DB"
	@echo "    postgres-down    - Stop and remove the postgres container"
	@echo "    create-db        - Create a new DB"
	@echo "    drop-db          - Drop the DB"
	@echo "    migrate-up       - Migrate DB to the latest SQL file"
	@echo "    migrate-down     - Migrate DB down to 1 previous version"
	@echo "    migrate-create   - Create the next up and down sql files"
	@echo "    gen-db-models    - Generate DB models"
	@echo "    server-build     - Build the server application"
	@echo "    server-run       - Build and run the server application"
	@echo "    server-test      - Run the tests"
	@echo "    server-nuke      - Remove the containers and generated data"
	@echo ""
	@echo "  Web tasks:"
	@echo "    web-install      - Install web dependencies"
	@echo "    web-build        - Build the web application"
	@echo "    web-dev          - Start web development server"
	@echo "    web-lint         - Run web linter"
	@echo "    web-nuke         - Remove web generated files and dependencies"
	@echo ""
	@echo "  Full Application tasks:"
	@echo "    build            - Build both server and web applications"
	@echo "    run              - Build and run the server (which serves the web app)"
	@echo "    dev              - Run the server and web development server"
	@echo "    test             - Run the tests"
	@echo "    nuke             - Clean all generated files"

# Server tasks
.PHONY: postgres-up
postgres-up:
	@mkdir -p $${SERVER__DATA_DIR}
	@docker compose -f $(SERVER_DIR)/compose.yml --env-file $(SERVER_DIR)/dev.env up -d

.PHONY: postgres-down
postgres-down:
	@docker compose -f $(SERVER_DIR)/compose.yml --env-file $(SERVER_DIR)/dev.env down

.PHONY: create-db
create-db:
	@docker exec -it $${DB__CONTAINER__NAME} createdb --username=$${DB__USER} $${DB__NAME}

.PHONY: drop-db
drop-db:
	@docker exec -it $${DB__CONTAINER__NAME} dropdb --username=$${DB__USER} $${DB__NAME}

.PHONY: migrate-up
migrate-up:
	@migrate -path $(DB_MIGRATION_PATH) -database $${DB__DSN} -verbose up

.PHONY: migrate-down
migrate-down:
	@migrate -path $(DB_MIGRATION_PATH) -database $${DB__DSN} -verbose down 1

.PHONY: migrate-create
migrate-create:
	@migrate create -ext sql -dir $(DB_MIGRATION_PATH) -seq $$MIGRATION_FILE_NAME

.PHONY: gen-db-models
gen-db-models:
	@jet -dsn="$${DB__DSN}" -schema=public -path=$(DB_GEN_MODELS_PATH)

.PHONY: server-build
server-build:
	@mkdir -p $(SERVER_DIR)/bin
	@cd $(SERVER_DIR) && go build -o $(SERVER_BUILD_OUTPUT) ./cmd/main.go

.PHONY: server-run
server-run: server-build
	@$(SERVER_BUILD_OUTPUT)

.PHONY: server-test
server-test:
	@cd $(SERVER_DIR) && go test ./...

.PHONY: server-nuke
server-nuke: postgres-down
	@sudo rm -rf $${SERVER__DATA_DIR}
	@rm -rf $(SERVER_DIR)/bin
	@rm -rf $(SERVER_STATIC_DIR)

# Web tasks
.PHONY: web-install
web-install:
	@cd $(WEB_DIR) && pnpm install

.PHONY: web-build
web-build: web-install
	@cd $(WEB_DIR) && pnpm run build

.PHONY: web-dev
web-dev: web-install
	@cd $(WEB_DIR) && pnpm run dev

.PHONY: web-lint
web-lint: web-install
	@cd $(WEB_DIR) && pnpm run lint

.PHONY: web-nuke
web-nuke:
	@rm -rf $(WEB_DIR)/node_modules
	@rm -rf $(WEB_DIR)/dist

# Full Application tasks
.PHONY: build
build: web-build server-build

.PHONY: run
run: build
	@rm -rf $(SERVER_STATIC_DIR)
	@ln -s $(WEB_DIR)/dist $(SERVER_STATIC_DIR)
	@$(MAKE) server-run

.PHONY: dev
dev: web-dev server-run

.PHONY: test
test: server-test

.PHONY: nuke
nuke: web-nuke server-nuke