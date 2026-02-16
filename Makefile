.PHONY: test test-verbose test-race test-cover test-short build clean lint

## Run all tests
test:
	go test ./...

## Run all tests with verbose output
test-verbose:
	go test ./... -v

## Run all tests with race detector
test-race:
	go test ./... -race

## Run tests with coverage report (generates coverage.html)
test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Run only short tests (skips long-running tests)
test-short:
	go test ./... -short

## Run all tests with race detector and verbose output
test-all:
	go test ./... -v -race -count=1

## Build all packages
build:
	go build ./...

## Run go vet
lint:
	go vet ./...

## Remove generated files
clean:
	rm -f coverage.out coverage.html
