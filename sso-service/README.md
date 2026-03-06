# SSO Service

Minimal SSO service written in Go.

## Features

- User registration and login (PostgreSQL)
- Access/refresh tokens (PASETO)
- Refresh sessions stored in Redis with TTL
- Protected user endpoints with `Authorization: Bearer <access_token>`
- `/healthz` endpoint
- Graceful shutdown (SIGINT/SIGTERM) and optional remote shutdown endpoint

## Tech stack

- Go
- Gin
- PostgreSQL (`pgx` / `pgxpool`)
- Redis (`go-redis`)
- Migrations: `golang-migrate`
- Tokens: PASETO
- Docker / docker-compose

## Run

```bash
cp .env.example .env
docker compose up --build
```

Service listens on `HTTP_ADDR` (default `:8081`).

## Endpoints

### Public

- `GET /healthz`
- `POST /v1/auth/register`
- `POST /v1/auth/login`
- `POST /v1/auth/refresh`

### Protected

All `/v1/users/*` endpoints require:

`Authorization: Bearer <access_token>`

- `GET /v1/users?skip=0&limit=10`
- `GET /v1/users/:id`
- `PATCH /v1/users/:id`
- `DELETE /v1/users/:id`

### Optional admin

If `SHUTDOWN_TOKEN` is set, the service exposes:

- `POST /v1/admin/shutdown`

Header:

`X-Shutdown-Token: <SHUTDOWN_TOKEN>`

This triggers graceful shutdown (useful when API Gateway needs to stop the service).
