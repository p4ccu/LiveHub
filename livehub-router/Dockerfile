# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS build

WORKDIR /src

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/livehub-router \
    ./cmd/server

FROM alpine:3.20

# Reuse the CA bundle from the builder instead of running apk, which keeps the
# image build fast and works on networks that cannot reach the Alpine CDN.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/livehub-router /usr/local/bin/livehub-router

# Numeric non-root user; no passwd entry is required.
USER 10001:10001
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/livehub-router"]
