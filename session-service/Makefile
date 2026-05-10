.PHONY: proto sqlc build test run

proto:
	buf generate

sqlc:
	sqlc generate

build:
	go build -o bin/session-service ./cmd/session-service

test:
	go test ./...

run: build
	./bin/session-service
