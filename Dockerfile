FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/notifier ./cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/notifier /app/notifier
COPY --from=builder /app/config /app/config
ENTRYPOINT ["/app/notifier", "-c", "config/config.yaml"]
