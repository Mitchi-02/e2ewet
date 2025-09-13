FROM golang:1.24.4-alpine3.22 AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o core-traceability-server main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/core-traceability-server .

COPY --from=builder /app/.env.example .env.example


# Default command
CMD ["./core-traceability-server"]
