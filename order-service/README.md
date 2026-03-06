# order-service

Minimal order orchestration service for the restaurant project.

## What is implemented

- menu read/admin flows
- item admin flows
- order creation and order polling
- Redis cache for hot reads
- PostgreSQL persistence and migrations
- transactional outbox
- Kafka worker for publishing cook tasks
- Kafka worker for consuming cook completion events

## Stack

- Go
- Gin
- PostgreSQL
- Redis
- Redpanda (Kafka-compatible broker)
- pgx
- squirrel
- golang-migrate

## Processes

This service is split into three binaries:

- `order-service` - HTTP API
- `outbox-publisher` - reads pending outbox events from PostgreSQL and publishes them to Kafka
- `cook-consumer` - consumes `cook.done` events and updates order state

They share the same codebase and image, but run as separate containers in `docker-compose`.

## HTTP endpoints

### Client

- `GET /healthz`
- `GET /menu?kind=main&subkind=`
- `POST /orders`
- `GET /orders/:id`
- `GET /orders?offset&limit`

### Admin

- `POST /admin/shutdown`
- `GET /admin/menus?offset&limit`
- `GET /admin/menus/:id`
- `POST /admin/menus`
- `PATCH /admin/menus/:id`
- `POST /admin/menus/:id/activate`
- `PUT /admin/menus/:menu_id/items/:item_id`
- `GET /admin/items?offset&limit`
- `POST /admin/items`
- `PATCH /admin/items/:id`

## Auth model

The service currently expects gateway-forwarded headers:

- `X-User-ID`
- `X-User-Role`

Admin endpoints require `X-User-Role: admin`.

## Kafka topics

- `cook.tasks`
- `cook.done`

Topics are created automatically by `docker-compose`.

## Run locally

```bash
make up
make logs
```

Health check:

```bash
curl http://localhost:8082/healthz
```

List topics:

```bash
make kafka-topics
```

Stop and remove containers:

```bash
make down
```

Full reset with volumes:

```bash
make db-reset
```
