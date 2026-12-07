# syntax=docker/dockerfile:1

# --- Web UI ---
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- Go binary (pure Go sqlite, no CGO) ---
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/jobtrack ./cmd/jobtrack

# --- Runtime ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app \
 && mkdir -p /app/data && chown app:app /app/data
WORKDIR /app
COPY --from=build /out/jobtrack ./jobtrack
COPY migrations ./migrations
COPY --from=web /web/dist ./web/dist
USER app
ENV APP_ENV=prod LOG_FORMAT=json PORT=8080 DB_PATH=/app/data/jobtrack.db WEB_DIST=/app/web/dist
EXPOSE 8080
VOLUME /app/data
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:${PORT}/api/health || exit 1
ENTRYPOINT ["./jobtrack"]
