# syntax=docker/dockerfile:1

# One compile for all Go services — avoids 8× duplicate golang layers and build cache on `compose up --build`.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
COPY protocol/go.mod protocol/go.sum* ./protocol/
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -e; \
    for svc in user-service product-service inventory-service order-service payment-service \
        notification-service analytics-service cdc-sync-service rating-service flash-sale-service api-gateway db-migrator readmodel-rebuild; do \
      CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/"$svc" ./cmd/"$svc"; \
    done

FROM alpine:3.20
ARG VERSION=dev
ARG VCS_REF=unknown
LABEL org.opencontainers.image.title="MiniMall Go Services" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}"
WORKDIR /app
COPY --from=build /out/ /app/bin/
COPY configs /app/configs
EXPOSE 8080 9090
