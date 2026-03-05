FROM golang:1.23-alpine AS build

WORKDIR /app
COPY . .

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./bin/order-service ./cmd/order-service

FROM alpine:latest AS final
RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=build /app/bin/order-service ./

ENTRYPOINT ["./order-service"]