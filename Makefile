-include .env
export

.PHONY: run build test fmt vet migrate-up migrate-down migrate-force docker-up docker-down docker-server start stop logs restart restart-logs

run:
	go run ./cmd/server

build:
	docker compose build app

start:
	docker compose up -d

stop:
	docker compose down

restart:
	docker restart my-payment

logs:
	docker compose logs -f

restart-logs:
	$(MAKE) restart
	$(MAKE) logs

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-force:
	migrate -path migrations -database "$(DATABASE_URL)" force $(v)

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-server:
	docker compose up --build server
