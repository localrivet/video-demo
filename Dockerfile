# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy source code
COPY backend/ ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o video-chat .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary
COPY --from=builder /app/video-chat .

# Copy static files
COPY frontend/build ./static

# Create autocert cache directory
RUN mkdir -p /var/lib/autocert

EXPOSE 80 443

CMD ["./video-chat"]
