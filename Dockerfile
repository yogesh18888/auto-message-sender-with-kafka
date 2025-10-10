# Use official Go base image
FROM golang:1.20-alpine3.18

# Set working directory inside the container
WORKDIR /app

# Install git (needed for go get) and ca-certificates
RUN apk update && apk add --no-cache git ca-certificates && update-ca-certificates

# Copy go mod and sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the code, including config directory
COPY . .

# Build the app
RUN go build -o main ./cmd/main.go

# Expose port
EXPOSE 8082

# Run the executable
CMD ["./main"]
