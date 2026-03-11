# Stage 1: The Builder 
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy everything into the container
COPY . .

# Build the Go application by pointing exactly to where main.go lives
RUN go build -o launcher ./cmd/server


# Stage 2: The Final Product
FROM alpine:latest

WORKDIR /app

# Copy the compiled "launcher" from the builder stage
COPY --from=builder /app/launcher .

# Copy your frontend folders so the Go server can render them
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

# Tell the container which port your Go app uses
EXPOSE 8080

# Command to run the app when the container starts
CMD ["./launcher"]
