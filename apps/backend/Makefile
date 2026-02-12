# Makefile - Linux/WSL compatible commands

.PHONY: build run test clean docker-build docker-run

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

clean:
	rm -rf bin/

# Docker
docker-build:
	docker build -t infra-backend:latest .

docker-run:
	docker run --rm -p 8080:8080 infra:latest

# Run with debug logging
run-debug:
	LOG_LEVEL=debug go run ./cmd/server

# Run on custom port
run-port:
	PORT=3000 go run ./cmd/server
