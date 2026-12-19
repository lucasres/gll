# syntax=docker/dockerfile:1

# Build stage
FROM docker.io/library/golang:1.27-alpine AS builder

WORKDIR /app

# COPY go.mod go.sum* ./
# RUN go mod download

COPY . .

# RUN CGO_ENABLED=0 GOOS=linux \
#     go build -ldflags="-s -w" -o /app/bin/server .

# Production stage
# FROM gcr.io/distroless/static-debian12:nonroot AS production

# WORKDIR /app

# COPY --from=builder /app/bin/server /app/server

# EXPOSE 8080

# USER nonroot:nonroot

# ENTRYPOINT ["/app/server"]
