FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./bin/sso-service ./cmd/sso-service

FROM alpine:latest AS final
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /app/bin/sso-service ./
ENTRYPOINT [ "./sso-service" ]