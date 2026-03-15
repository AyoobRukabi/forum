# Dev Note: Using Alpine as the builder because it keeps the footprint minimal.
FROM golang:alpine AS builder

# Dev Note: We must install gcc and musl-dev here because the go-sqlite3 driver requires CGO to compile properly.
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Dev Note: CGO_ENABLED=1 is mandatory here to ensure the C-based SQLite driver compiles successfully for the Linux container.
RUN CGO_ENABLED=1 GOOS=linux go build -o forum-app ./cmd/server/main.go

# --- Final Stage ---
# Dev Note: Starting fresh with a lean Alpine image for the final runtime.
FROM alpine:latest

# Dev Note: Adding certificates for secure external web traffic. Standard best practice for production deployments.
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Dev Note: Applying standard OCI metadata directly to the image so it's statically visible in the repository.
LABEL org.opencontainers.image.title="literary-lions-forum" \
    org.opencontainers.image.description="Book club forum built with Go, SQLite and Docker" \
    org.opencontainers.image.authors="Abderahmane Nouari"

# Dev Note: Explicitly building the directory tree before copying files to prevent any fragile path-resolution errors.
RUN mkdir -p internal/database data ui/static/uploads/avatars

COPY --from=builder /app/forum-app .
COPY --from=builder /app/ui ./ui
COPY --from=builder /app/internal/database/migrations.sql ./internal/database/migrations.sql

EXPOSE 8080

# Dev Note: Execute the compiled binary to start the server.
CMD ["./forum-app"]