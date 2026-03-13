# syntax=docker/dockerfile:1

# ==========================================================
# STAGE 1: Build Stage
# We use the golang alpine image to compile the binary.
# ==========================================================
FROM golang:alpine AS builder

# Spec Requirement: Apply metadata to Docker objects
LABEL maintainer="Literary Lions Dev Team"
LABEL version="1.0"
LABEL description="Literary Lions Forum - Book Club Platform"

WORKDIR /app

# We need gcc and musl-dev because the go-sqlite3 driver requires CGO to compile
RUN apk add --no-cache gcc musl-dev

# Download Go modules first to leverage Docker caching
COPY go.mod ./
# Note: If you also have a go.sum file in your folder, change the line above to: COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code into the builder
COPY . .

# Build the binary. CGO_ENABLED=1 is strictly required for SQLite.
RUN CGO_ENABLED=1 GOOS=linux go build -o forum ./cmd/server

# ==========================================================
# STAGE 2: Final Stage
# We use a clean alpine image to run the compiled binary, 
# leaving all the heavy Go compiler tools behind.
# ==========================================================
FROM alpine:latest

WORKDIR /root/

# Create the data directory so SQLite has a place to generate forum.db safely
RUN mkdir -p /root/data

# Copy the compiled binary from the builder stage
COPY --from=builder /app/forum .

# Copy the necessary frontend and database template files
COPY --from=builder /app/ui ./ui
COPY --from=builder /app/internal/database/migrations.sql ./internal/database/

# Expose the port our Go server listens on
EXPOSE 8080

# Command to execute when the container spins up
CMD ["./forum"]