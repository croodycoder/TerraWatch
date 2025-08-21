# Dockerfile

# --- Stage 1: Build the Go binary ---
# Use a specific Go version for reproducible builds
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum files to download dependencies (best practice)
COPY go.mod ./
# RUN go mod download # We don't have external deps yet, but good to have

# Copy the source code
COPY *.go ./

# Build the Go app. CGO_ENABLED=0 is important for a static binary that can run in a minimal container.
# -o /TerraWatch creates the binary at the root named 'TerraWatch'
RUN CGO_ENABLED=0 GOOS=linux go build -o /TerraWatch

# --- Stage 2: Create the final, minimal image ---
# Use an official HashiCorp Terraform image. This is great because it has
# Terraform pre-installed and configured correctly.
FROM hashicorp/terraform:1.3.7

# Copy our compiled binary from the 'builder' stage into the final image's path.
COPY --from=builder /TerraWatch /usr/bin/TerraWatch

# Set the entrypoint for the container. When the GitHub Action runs this container,
# this is the command that will be executed by default.
ENTRYPOINT ["TerraWatch"]