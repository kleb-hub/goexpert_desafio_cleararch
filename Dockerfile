# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o appCleanArch ./cmd

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/appCleanArch .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8000 50051 8080

CMD ["./appCleanArch"]
