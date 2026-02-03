.PHONY: build test clean install lint

BINARY_NAME=tknctl
VERSION?=0.1.0
COMMIT?=$(shell git rev-parse --short HEAD)
BUILD_FLAGS=-ldflags="-X main.version=$(VERSION) -X main.commit=$(COMMIT)"

build:
	go build $(BUILD_FLAGS) -o $(BINARY_NAME) ./cmd/tknctl

install: build
	sudo mv $(BINARY_NAME) /usr/local/bin/

test:
	go test -v -race -coverprofile=coverage.out ./...

coverage: test
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -f $(BINARY_NAME) coverage.out coverage.html
	go clean

lint:
	golangci-lint run --enable-all --timeout 5m

fmt:
	gofmt -s -w .
	goimports -w .

mod:
	go mod tidy
	go mod download

run:
	go run ./cmd/tknctl $(ARGS)

.DEFAULT_GOAL := build
