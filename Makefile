.PHONY: build run test fmt

build:
	go build -o bin/aitop ./cmd/aitop

run:
	go run ./cmd/aitop

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal
