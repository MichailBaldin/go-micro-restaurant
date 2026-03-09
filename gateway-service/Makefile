SHELL := /bin/bash
COMPOSE := docker compose
APP := api-gateway

.PHONY: up down restart logs ps build pull app-shell clean swagger help

help:
	@echo "Targets:"
	@echo "  make up         - start api-gateway (build if needed)"
	@echo "  make down       - stop containers"
	@echo "  make restart    - restart api-gateway"
	@echo "  make logs       - follow logs"
	@echo "  make ps         - show containers"
	@echo "  make build      - build images"
	@echo "  make pull       - pull images"
	@echo "  make app-shell  - shell into api-gateway container"
	@echo "  make clean      - remove containers, volumes and orphans"
	@echo "  make swagger    - generate swagger docs"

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

clean:
	$(COMPOSE) down -v --remove-orphans

swagger:
	swag init -g ./cmd/api-gateway/main.go -o ./docs --parseInternal true