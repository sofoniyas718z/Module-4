# ---- Build stage ----
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /api ./cmd/api

# ---- Final stage ----
FROM alpine:latest

WORKDIR /app

RUN adduser -D appuser && mkdir -p /app/uploads

COPY --from=builder /api ./api

ENV API_ADDR=:8080
ENV APP_ENV=production
ENV UPLOAD_DIR=/app/uploads
ENV MAX_UPLOAD_BYTES=5242880

EXPOSE 8080

USER appuser

CMD ["./api"]