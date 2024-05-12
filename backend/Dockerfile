FROM golang:1.22.3-alpine3.19 AS builder

WORKDIR /app

# Install dependencies and apply all security updates
RUN apk update && \
    apk add --no-cache --upgrade git && \
    apk upgrade --no-cache -a && \
    rm -rf /var/cache/apk/* /tmp/* /var/tmp/*

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

FROM alpine:3.19.1

# Create non-root user first
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Install dependencies with latest versions, apply all security updates, and clean up
RUN apk update && \
    apk add --no-cache --upgrade ca-certificates ffmpeg && \
    apk upgrade --no-cache -a && \
    apk cache clean && \
    rm -rf /var/cache/apk/* /tmp/* /var/tmp/* /root/.cache

# Create app directory and set ownership before copying
RUN mkdir -p /app && \
    chown -R appuser:appuser /app

WORKDIR /app

COPY --from=builder /app/main .

# Ensure ownership is correct
RUN chown appuser:appuser /app/main && \
    chmod +x /app/main

USER appuser

EXPOSE 8080

CMD ["./main"]
