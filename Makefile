.PHONY: run build db-up db-down migrate-up migrate-down

include .env
export

run:
	@go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down