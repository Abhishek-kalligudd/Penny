.PHONY: run test seed lint

run:
	go run ./cmd/server

test:
	go test -v ./...

seed:
	go run ./cmd/seed

lint:
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; fi
