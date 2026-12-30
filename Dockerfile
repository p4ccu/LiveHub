# syntax=docker/dockerfile:1
# ===== LiveHub Router: Go static binary =====
# Build context is the repository root; livehub-macos/ and deployment files are
# excluded by .dockerignore.

# Patch-pinned + digest-pinned (multi-arch index) for reproducible builds.
ARG BASE_IMAGE=golang:1.23.4-alpine@sha256:c23339199a08b0e12032856908589a6d41a0dab141b8b3b21f156fc571a3f1d3
ARG RUNTIME_IMAGE=alpine:3.20.3@sha256:1e42bbe2508154c9126d48c2b8a75420c3544343bf86fd041fb7527e017a4b4a

FROM ${BASE_IMAGE} AS build

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOTOOLCHAIN=local \
    GOPROXY=${GOPROXY}

WORKDIR /src

# Dependency layer first (cache-friendly).
COPY livehub-router/go.mod livehub-router/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY livehub-router/cmd ./cmd
COPY livehub-router/internal ./internal

ARG APP_VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -buildvcs=false \
      -ldflags="-s -w -X main.version=${APP_VERSION}" \
      -o /out/livehub-router \
      ./cmd/server

FROM ${RUNTIME_IMAGE}

ARG APP_VERSION=dev
ARG VCS_REF=unknown

LABEL org.opencontainers.image.title="LiveHub Router" \
      org.opencontainers.image.description="Routes iOS Shortcuts share links to XHS/dtk parsers and the macOS Live Photo agent" \
      org.opencontainers.image.version="${APP_VERSION}" \
      org.opencontainers.image.source="https://github.com/p4ccu/LiveHub" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.licenses="MIT"

ENV TZ=Asia/Shanghai \
    APP_VERSION=${APP_VERSION}

# Reuse the builder CA bundle; the runtime image never runs apk.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/livehub-router /usr/local/bin/livehub-router

RUN printf '%s\n' "${APP_VERSION}" > /VERSION \
    && chmod 0444 /VERSION

USER 10001:10001
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD ["wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]

ENTRYPOINT ["/usr/local/bin/livehub-router"]
