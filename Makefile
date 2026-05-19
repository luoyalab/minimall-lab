SERVICES := registry-service user-service product-service inventory-service order-service payment-service notification-service api-gateway

.PHONY: build test up down logs ps tidy

build:
	go build ./...

test:
	go test ./...

tidy:
	go mod tidy

up:
	docker compose up --build

down:
	docker compose down -v

logs:
	docker compose logs -f

ps:
	docker compose ps
