FROM golang:1.25-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/cook-service ./cmd/cook-service

FROM alpine:3.22 AS final
RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=build /out/cook-service /app/cook-service

CMD ["/app/cook-service"]