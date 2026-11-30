VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test vet fmt run-server run-agent clean

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/gowatch ./cmd/gowatch

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

run-server: build
	./bin/gowatch server

run-agent: build
	./bin/gowatch agent --once

clean:
	rm -rf bin
