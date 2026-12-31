# syntax=docker/dockerfile:1

FROM node:26-alpine AS builder

WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

COPY web/ ./
RUN npm run build

FROM nginx:1.31.11-alpine AS runtime

# The official entrypoint starts as root by default. Pre-create its writable
# paths, then run the master and workers entirely as the nginx user instead.
RUN touch /var/run/nginx.pid \
    && chown -R nginx:nginx /var/cache/nginx /var/run/nginx.pid

COPY --chmod=0644 deploy/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /src/dist /usr/share/nginx/html

USER nginx:nginx
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=6 \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
