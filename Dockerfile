# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

FROM alpine:3.21
RUN addgroup -S penny && adduser -S -G penny penny
WORKDIR /app

COPY --from=builder /out/server /app/server
COPY --from=builder /out/seed /app/seed
RUN mkdir -p /app/data && chown -R penny:penny /app

USER penny
EXPOSE 8080

ENV APP_ENV=production
ENV PORT=8080
ENV DATABASE_PATH=/app/data/penny.db

CMD ["/app/server"]
