# Common backend tasks. Run from backend/.
.PHONY: run build test test-short vet fmt

run:            ## Start the API (reads .env if present)
	go run ./cmd/server

build:          ## Build the server binary into bin/
	go build -o bin/server ./cmd/server

test:           ## Unit + end-to-end API tests (starts an embedded PostgreSQL)
	go test ./... -count=1

test-short:     ## Unit tests only, no database
	go test -short ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
