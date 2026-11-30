# Multi-stage hardened Go build for Stoa Core
# Keep in sync with GO_VERSION in .github/workflows/ci.yml (CI checks this).
FROM golang:1.26.11-alpine3.23 AS builder

WORKDIR /src

# Copy module manifests first for better layer caching
COPY backend/go.mod ./backend/
WORKDIR /src/backend
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/stoa ./cmd/stoa

# Minimal non-root runtime stage (distroless static)
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/stoa /app/stoa

EXPOSE 8080
USER nonroot:nonroot

# Exec-form ENTRYPOINT ensures SIGTERM reaches PID 1 directly
ENTRYPOINT ["/app/stoa"]
