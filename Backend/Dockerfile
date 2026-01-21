# Use official lightweight Go image
FROM golang:1.20-alpine

# Set working directory
WORKDIR /app

# Copy everything (no missing file errors)
COPY . .

# Download dependencies (creates go.sum automatically if missing)
RUN go mod tidy

# Allow dynamic build target (default = backend)
ARG SERVICE_PATH=./cmd/server

# Build the binary
RUN go build -o app $SERVICE_PATH

# Expose port for runtime (API = 8080, WS = 8081 etc.)
EXPOSE 8080

# Run the built binary
CMD ["/app/app"]
