LINTER := $(if $(wildcard bin/golangci-lint),bin/golangci-lint,golangci-lint)

.PHONY: build test lint lint-fix

build:
	go build -o bin/hexlet-path-size ./cmd/hexlet-path-size

test:
	go test ./...

lint:
	$(LINTER) run ./...

lint-fix:
	$(LINTER) run --fix ./...
