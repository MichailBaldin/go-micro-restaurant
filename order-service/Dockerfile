FROM golang:1.25-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/order-service ./cmd/order-service && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/outbox-publisher ./cmd/outbox-publisher && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/cook-consumer ./cmd/cook-consumer

FROM alpine:3.22 AS final
RUN apk add --no-cache ca-certificates wget
WORKDIR /app

COPY --from=build /out/order-service /app/order-service
COPY --from=build /out/outbox-publisher /app/outbox-publisher
COPY --from=build /out/cook-consumer /app/cook-consumer

ENTRYPOINT ["/app/order-service"]