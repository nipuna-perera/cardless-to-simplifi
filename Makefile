.PHONY: build test clean run install-deps lint install

BINARY_NAME=cardless-to-simplifi
BINARY_PATH=./bin/$(BINARY_NAME)

build:
	go build -o $(BINARY_PATH) cmd/cardless-to-simplifi/main.go

test:
	go test -race -cover ./...

clean:
	go clean
	rm -rf bin/

run: build
	$(BINARY_PATH) -input test/sample_input.csv -output test/sample_output.csv

install-deps:
	go mod download
	go mod tidy

lint:
	golangci-lint run

install:
	go install ./...

help:
	@echo "Available targets:"
	@echo "  build       - Build the binary"
	@echo "  test        - Run tests with coverage"
	@echo "  clean       - Clean build artifacts"
	@echo "  run         - Build and run with sample data"
	@echo "  install-deps- Install and tidy dependencies"
	@echo "  lint        - Run golangci-lint"
	@echo "  help        - Show this help message"

.DEFAULT_GOAL := build
