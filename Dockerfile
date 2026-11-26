# ---- Build Stage ----
FROM golang:1.26-alpine AS build

WORKDIR /app

# Copy module files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Now copy sources
COPY cmd ./cmd
COPY internal ./internal

# Which binary to build: api or draft-agent
ARG SERVICE=api
RUN go build -o /app/bin/service ./cmd/${SERVICE}

# ---- Production Stage ----
FROM alpine:latest AS production

WORKDIR /app

COPY --from=build /app/bin/service ./service
COPY web ./web

COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["./service"]
