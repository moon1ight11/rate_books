# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/ratebooks ./cmd

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/ratebooks /app/ratebooks

RUN mkdir -p /app/uploads/covers /app/uploads/authors /app/logs \
    && chown -R app:app /app

USER app

ENV ENV=production \
    BACKEND_PORT=8080 \
    UPLOAD_DIR=/app/uploads/covers \
    AUTHOR_PHOTO_DIR=/app/uploads/authors \
    LOG_FILE=/app/logs/app.log

EXPOSE 8080

ENTRYPOINT ["/app/ratebooks"]
