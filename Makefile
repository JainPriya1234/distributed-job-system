APP_NAME=async-job-system

.PHONY: deps run-server run-worker build test fmt

deps:
	go mod tidy

run-server:
	go run cmd/server/main.go

run-worker:
	go run cmd/worker/main.go

build:
	go build ./...

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal ./pkg
