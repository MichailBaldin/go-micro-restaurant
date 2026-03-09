# go-micro-restaurant

A small Go microservices project that models a restaurant workflow end to end: authentication, menu management, order creation, asynchronous kitchen processing, and system observability.

## Services

- **api-gateway** — the single public entry point. Routes external traffic to internal services, validates access tokens for protected order endpoints, injects `X-User-ID` and `X-User-Role`, exposes health and Swagger.
- **sso-service** — registration, login, refresh token flow, user management, PostgreSQL + Redis, Swagger.
- **order-service** — items, menus, menu activation, order creation, order tracking, outbox publishing, cook-done consumption, PostgreSQL + Redis + Redpanda, Swagger.
- **kitchen-service** — consumes cook tasks, simulates preparation, stores execution history, publishes completion events, exposes health and metrics, PostgreSQL + Redpanda.

## Main flow

1. Admin logs in.
2. Admin creates items and a menu, attaches items to the menu, and activates it.
3. Client registers and logs in.
4. Client requests the active menu and creates an order.
5. `order-service` writes cook tasks to the outbox.
6. Outbox publisher sends tasks to Redpanda.
7. `kitchen-service` consumes tasks, simulates cooking, stores execution rows, and publishes done events.
8. `order-service` consumes done events, updates order items, and moves the order to `ready` when all items are done.

## Tech stack

- Go workspaces
- Gin
- PostgreSQL
- Redis
- Redpanda (Kafka API)
- Prometheus
- Grafana
- Loki + Promtail
- Swagger / OpenAPI (`swag` + Swagger UI)
- Docker Compose

## Public endpoints

### Gateway

Base URL: `http://localhost:8080`

- `GET /healthz`
- `GET /metrics`
- `GET /docs/index.html`
- `POST /api/v1/sso/v1/auth/register`
- `POST /api/v1/sso/v1/auth/login`
- `POST /api/v1/sso/v1/auth/refresh`
- `GET /api/v1/order/menu`
- `POST /api/v1/order/orders`
- `GET /api/v1/order/orders`
- `GET /api/v1/order/orders/:id`
- `POST /api/v1/order/admin/items`
- `POST /api/v1/order/admin/menus`
- `PUT /api/v1/order/admin/menus/:menu_id/items/:item_id`
- `POST /api/v1/order/admin/menus/:id/activate`

## Swagger

Swagger is maintained next to real handlers and routes during development, not in a separate fake documentation layer.

Generate docs locally after changing annotations:

```bash
cd gateway-service && make swagger
cd ../sso-service && make swagger
cd ../order-service && make swagger
```

Main UI:

- Gateway: `http://localhost:8080/docs/index.html`

If you publish internal service ports, you can also open:

- SSO: `http://localhost:8081/docs/index.html`
- Order: `http://localhost:8082/docs/index.html`

## Observability

### Metrics

Prometheus scrapes:

- `api-gateway`
- `sso-service`
- `order-service`
- `kitchen-service`

Available endpoints:

- Gateway: `GET /metrics`
- SSO: internal `:8081/metrics`
- Order: internal `:8082/metrics`
- Kitchen: internal `:8083/metrics`

Open:

- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`

Default Grafana credentials:

- user: `admin`
- password: `admin`

### Logs

Loki stores centralized container logs, Promtail ships Docker logs, and Grafana Explore is used to query them.

Open:

- Loki ready probe: `http://localhost:3100/ready`

Typical LogQL queries:

```logql
{service="api-gateway"}
{service="order-service"} |= "ERROR"
{service="kitchen-service"}
```

## Local run

Create the root `.env` with at least:

```env
TOKEN_SECRET=change-me
SHUTDOWN_TOKEN=change-me
```

Then start everything:

```bash
docker compose up -d --build
```

## Postman

Use the collection committed to the repository and create these environment variables:

Required:

- `baseUrl` = `http://localhost:8080`
- `adminEmail` = `admin@test.com`
- `adminPassword` = `pass1234`
- `clientName` = any value, for example `Mick`
- `clientEmail` = a unique email for each fresh registration run
- `clientPassword` = `password123`

Automatically filled by the collection:

- `adminAccessToken`
- `clientAccessToken`
- `item1Id`
- `item2Id`
- `item3Id`
- `item4Id`
- `menuId`
- `orderId`

Recommended execution order:

1. Admin login
2. Create items
3. Create menu
4. Attach items
5. Activate menu
6. Register client
7. Login client
8. Get active menu
9. Create order
10. Get order by ID / list orders

## Project notes

- `sso-service` owns users and tokens.
- `order-service` stores only `user_id` from JWT, not a local user projection.
- Kitchen is asynchronous and intentionally simple: one service, one worker pool, one small execution log table.
- The current setup is an MVP focused on clean service boundaries and observability rather than feature breadth.
