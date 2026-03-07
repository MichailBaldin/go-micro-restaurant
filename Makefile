SHELL := /bin/bash
COMPOSE := docker compose

.PHONY: up down restart logs ps build clean kafka-topics help

help:
	@echo "Targets:"
	@echo "  make up           - start the whole project"
	@echo "  make down         - stop containers"
	@echo "  make restart      - restart containers"
	@echo "  make logs         - follow logs"
	@echo "  make ps           - show containers"
	@echo "  make build        - build images"
	@echo "  make kafka-topics - list Kafka topics"
	@echo "  make clean        - remove containers, volumes and orphans"

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

logs:
	$(COMPOSE) logs -f --tail=200

ps:
	$(COMPOSE) ps

build:
	$(COMPOSE) build --no-cache

kafka-topics:
	$(COMPOSE) exec redpanda rpk topic list --brokers redpanda:9092

clean:
	$(COMPOSE) down -v --remove-orphans
