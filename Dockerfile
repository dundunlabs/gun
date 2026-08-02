# --- Stage 1: Build the Go application ---
FROM golang:1.26-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy dependency logs first to leverage Docker caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Compile the binary with optimal production flags
# CGO_ENABLED=0 creates a statically linked binary needed for 'scratch'
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o cmd/db/migrate cmd/db/migrate.go

# --- Stage 2: Final minimal runtime environment ---
FROM scratch

# Set working directory
WORKDIR /

# Copy the pre-built binary from the builder stage
COPY --from=builder /app/main /main
COPY --from=builder /app/cmd/db/migrate /cmd/db/migrate

# Expose the application port (change 8080 to your app's port)
EXPOSE 8080

# Run the compiled binary
ENTRYPOINT ["/main"]
