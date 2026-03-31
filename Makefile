# Makefile for golang-technical-assesment-v2

.PHONY: help docker-up docker-down run test

help:
	@echo "Usage: make [target]"
	@echo "  docker-up   Start the service dependencies via docker compose"
	@echo "  docker-down Stop docker compose"
	@echo "  run         Run the app locally (go run cmd/api/main.go)"
	@echo "  test        Run unit tests (go test -v ./...)"

docker-up:
	docker compose up -d

docker-down:
	docker compose down

generate:
	go generate -v ./...

run:
	go run cmd/api/main.go

test:
	go test -v ./...

scan:
	trivy fs --scanners vuln,secret,misconfig .