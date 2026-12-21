# Stage 1: Build Vue 3 frontend natively on build host (no QEMU emulation)
FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Stage 2: Cross-compile pure-Go single binary natively on build host (CGO_ENABLED=0)
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS backend-builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend-builder /app/backend/internal/web/dist ./internal/web/dist
ARG APP_VERSION=0.3.1
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w -X teamboard/internal/httpapi.Version=${APP_VERSION}" -o /out/teamboard ./cmd/server

# Stage 3: Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 teamboard
WORKDIR /app
COPY --from=backend-builder /out/teamboard /usr/local/bin/teamboard
RUN mkdir -p /app/data /app/backups /app/uploads && chown -R teamboard:teamboard /app
USER teamboard

ENV APP_ENV=production \
    HOST=0.0.0.0 \
    PORT=8000 \
    DB_DRIVER=sqlite \
    SQLITE_DB_PATH=/app/data/teamboard.db \
    BACKUP_ENABLED=true \
    BACKUP_DIR=/app/backups \
    BACKUP_INTERVAL_HOURS=24 \
    BACKUP_RETAIN_DAYS=14 \
    UPLOAD_DIR=/app/uploads

VOLUME ["/app/data", "/app/uploads"]
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:8000/api/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/teamboard"]
CMD ["serve"]
