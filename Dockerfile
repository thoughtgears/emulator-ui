# Multi-stage Dockerfile for building and running the PubSub UI application

###################################
# Base image                      #
###################################
FROM golang:1.25-alpine AS base

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

WORKDIR /app

###################################
# Test the application code       #
###################################
FROM base AS test

COPY . .

RUN go test -v ./... -coverprofile=coverage.out

###################################
# Build stage with optimizations  #
###################################
FROM base AS builder

COPY . .

# Build with optimizations for smaller binary:
# - CGO_ENABLED=0: static binary
# - -ldflags="-s -w": strip debug info and symbol table
# - -trimpath: remove file system paths from binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /app-binary \
    main.go

###################################
# Artifact from the builder stage #
###################################
FROM scratch AS production

# Copy CA certificates for HTTPS calls
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary with a generic name
COPY --from=builder /app-binary /app

EXPOSE 8080

ENTRYPOINT ["/app"]