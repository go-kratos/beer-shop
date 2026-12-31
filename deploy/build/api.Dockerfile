# syntax=docker/dockerfile:1

FROM golang:1.27.5-alpine AS builder

WORKDIR /src

# Override at build time for another region or an internal module mirror.
# go.sum still verifies every downloaded module.
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY api ./api
COPY internal ./internal
COPY pkg ./pkg
COPY cmd ./cmd

ARG TARGETOS=linux
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH:-$(go env GOARCH)}" \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.25 AS runtime

RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app

WORKDIR /app
COPY --from=builder --chown=10001:10001 /out/server /app/server
COPY --chown=10001:10001 --chmod=0644 configs/config.yaml /app/configs/config.yaml
# Host directory permissions are preserved by COPY; ensure the non-root user
# can traverse the configuration directory even from restrictive workspaces.
RUN chmod 0755 /app/configs && chown 10001:10001 /app/configs

USER 10001:10001
EXPOSE 8000 9000

HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=6 \
    CMD wget -q -O /dev/null http://127.0.0.1:8000/healthz || exit 1

ENTRYPOINT ["/app/server"]
CMD ["-conf", "/app/configs"]
