.PHONY: build run build-migrate migrate-up migrate-down

GOEXE := $(shell go env GOEXE)

build:
	@mkdir -p bin
	@go build -o bin/api$(GOEXE) ./cmd/api

build-migrate:
	@mkdir -p bin
	@go build -o bin/migrate$(GOEXE) ./cmd/migrate

run: build
	@./bin/api$(GOEXE)

migrate-up: build-migrate
	@./bin/migrate$(GOEXE) up

migrate-down: build-migrate
	@./bin/migrate$(GOEXE) down