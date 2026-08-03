SHELL := /bin/sh

.PHONY: run test fmt vet sqlc migrate-up migrate-down docker-up docker-down

run:
	go run ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

sqlc:
	sqlc generate

migrate-up:
	migrate -path migrations -database "$${DATABASE_URL}" up

migrate-down:
	migrate -path migrations -database "$${DATABASE_URL}" down 1

docker-up:
	docker compose up -d

docker-down:
	docker compose down
