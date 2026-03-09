SHELL := /bin/bash
COMPOSE := docker compose
APP := order-service
PUB := outbox-publisher
CON := cook-consumer
DB  := postgres
KAFKA := redpanda

.PHONY: up down restart logs ps build pull app-shell db-shell kafka-shell kafka-topics db-reset clean swagger help

help:
	@echo "Targets:"
	@echo "  make up           - start all services (build if needed)"
	@echo "  make down         - stop containers"
	@echo "  make restart      - restart order-service"
	@echo "  make logs         - follow logs"
	@echo "  make ps           - show containers"
	@echo "  make build        - build images"
	@echo "  make pull         - pull images"
	@echo "  make app-shell    - shell into order-service container"
	@echo "  make db-shell     - psql into postgres"
	@echo "  make kafka-shell  - shell into redpanda container"
	@echo "  make kafka-topics - list kafka topics"
	@echo "  make db-reset     - FULL WIPE: remove containers + volumes + orphans"
	@echo "  make clean        - alias to db-reset"
	@echo "  make swagger      - generate swagger docs"

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart $(APP)

logs:
	$(COMPOSE) logs -f --tail=200

ps:
	$(COMPOSE) ps

build:
	$(COMPOSE) build --no-cache

pull:
	$(COMPOSE) pull

app-shell:
	$(COMPOSE) exec $(APP) sh

db-shell:
	$(COMPOSE) exec $(DB) psql -U $${POSTGRES_USER:-postgres} -d $${POSTGRES_NAME:-postgres}

kafka-shell:
	$(COMPOSE) exec $(KAFKA) sh

kafka-topics:
	$(COMPOSE) exec $(KAFKA) rpk topic list

db-reset:
	$(COMPOSE) down -v --remove-orphans

clean: db-reset

swagger:
	swag init -g ./cmd/order-service/main.go -o ./docs --parseInternal true
