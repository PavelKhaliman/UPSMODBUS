FROM golang:1.22-alpine AS builder
ARG HTTP_PROXY
ARG HTTPS_PROXY
ARG NO_PROXY
ARG http_proxy
ARG https_proxy
ARG no_proxy
ENV HTTP_PROXY=${HTTP_PROXY} HTTPS_PROXY=${HTTPS_PROXY} NO_PROXY=${NO_PROXY} \
    http_proxy=${http_proxy:-$HTTP_PROXY} https_proxy=${https_proxy:-$HTTPS_PROXY} no_proxy=${no_proxy:-$NO_PROXY}
WORKDIR /app

# Cache dependencies first
RUN apk add --no-cache git ca-certificates && update-ca-certificates
ENV GOPROXY=https://proxy.golang.org,https://goproxy.io,https://goproxy.cn,direct \
    GOSUMDB=off
COPY go.mod .
COPY main.go ./
RUN go mod tidy

# Copy source
COPY . .

# Ensure module files are up to date after full source copy, then build static binary
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/collector ./

FROM alpine:3.20
RUN adduser -S -D -H -s /sbin/nologin appuser \
    && mkdir -p /var/log/collector \
    && chown appuser /var/log/collector

COPY --from=builder /app/collector /usr/local/bin/collector

USER appuser

ENV MODBUS_HOST=host.docker.internal \
    MODBUS_PORT=502 \
    UPS_IDS=1,2,3 \
    API_URL=http://laravel:8000/api/voltage \
    INTERVAL=5 \
    LOG_PATH=/var/log/collector/app.log

ENTRYPOINT ["/usr/local/bin/collector"]

