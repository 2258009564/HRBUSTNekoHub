# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /nekohub-server ./cmd/server

FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata tini \
    && addgroup -S app \
    && adduser -S -G app -h /app app
ENV TZ=Asia/Shanghai

COPY --from=builder --chown=app:app /nekohub-server /app/nekohub-server

USER app
EXPOSE 8080
ENTRYPOINT ["/sbin/tini", "--", "/app/nekohub-server"]
