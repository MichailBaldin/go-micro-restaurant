# api-gateway

Minimal HTTP gateway for the restaurant project.

## What is implemented

* unified entry point for client requests
* reverse proxy routing to internal services
* startup health checks for downstream services
* runtime monitoring of service availability
* request ID propagation across services
* graceful shutdown coordination

## Stack

* Go
* Gin
* net/http reverse proxy
* slog

## Processes

This service consists of a single binary:

* `api-gateway` — HTTP gateway

It receives external HTTP requests and forwards them to internal services.

## HTTP endpoints

### Client

Gateway forwards client requests to internal services.

SSO routes:

* `POST /api/v1/sso/v1/auth/login`
* `POST /api/v1/sso/v1/auth/refresh`
* `POST /api/v1/sso/v1/users`
* `GET /api/v1/sso/v1/users/me`

Order routes:

* `GET /api/v1/order/v1/menu`
* `POST /api/v1/order/v1/orders`
* `GET /api/v1/order/v1/orders/:id`
* `GET /api/v1/order/v1/orders?offset&limit`

### Gateway

* `GET /healthz`

### Admin

* `POST /admin/shutdown`

## Auth model

The gateway propagates authentication metadata to downstream services.

Headers used inside the system:

* `X-User-ID`
* `X-User-Role`

Admin endpoints require:

```
X-User-Role: admin
```

## Request tracing

The gateway uses request identifiers for tracing across services.

Headers used:

* `X-Request-ID`

If the header is not provided by the client it is generated automatically.

## Run locally

```bash
make up
make logs
```

Health check:

```bash
curl http://localhost:8080/healthz
```

Stop and remove containers:

```bash
make down
```