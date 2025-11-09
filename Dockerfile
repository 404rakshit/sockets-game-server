# ---- Build Stage ----
# Start with the official Go image. The 'alpine' version is a lightweight Linux.
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the Go module files and download dependencies.
# This is done in a separate step to leverage Docker's layer caching.
# Dependencies will only be re-downloaded if go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application's source code
COPY . .

# Compile the Go application.
# CGO_ENABLED=0 creates a statically linked binary (no external dependencies).
# GOOS=linux specifies the target operating system.
# -o /server names the output file '/server'.
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# ---- Final Stage ----
# Start with a minimal base image. Alpine is very small (~5MB).
FROM alpine:latest

# Copy ONLY the compiled binary from the 'builder' stage.
COPY --from=builder /server /server

# Expose port 8080 to the outside world.
EXPOSE 8080

# The command to run when the container starts.
CMD ["/server"]