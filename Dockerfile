# Stage 1: Build
# golang:1.23-alpine provides the Go toolchain. The final image won't include it —
# Go compiles to a single statically linked binary with no runtime dependencies.
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy dependency files first to leverage Docker layer caching.
# This layer only re-runs when go.mod or go.sum changes, not on every code change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 produces a pure Go binary (no C dependencies).
# -ldflags="-w -s" strips debug info and symbol tables, reducing binary size ~30%.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/api ./cmd/api

# Stage 2: Runtime
# The final image contains only the compiled binary + CA certificates.
# No Go toolchain, no source code, no build tools.
# Result: ~15MB image vs 300MB+ for a JVM-based equivalent.
FROM alpine:3.20

# ca-certificates is needed for TLS connections to external services.
RUN apk --no-cache add ca-certificates

COPY --from=builder /bin/api /bin/api

EXPOSE 8080
ENTRYPOINT ["/bin/api"]
