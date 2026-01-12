# ---------- Stage 1: Build ----------
FROM golang:1.24.3 AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go mod and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire service source code
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o app

# ---------- Stage 2: Final Image ----------
FROM alpine:latest

# Create non-root user first
RUN adduser -D -u 1000 appuser

# Set working directory to appuser's home
WORKDIR /home/appuser

# Copy the binary and mapping from the builder stage and set ownership
COPY --from=builder --chown=appuser:appuser /app/app .
COPY --from=builder --chown=appuser:appuser /app/mapping ./mapping

# Make binary executable
RUN chmod +x ./app

# Switch to non-root user
USER appuser

# Set binary as the entrypoint
ENTRYPOINT ["./app"]
