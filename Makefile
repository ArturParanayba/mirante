VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test vet clean

build:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/mirante-darwin-arm64 ./cmd/mirante
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/mirante-linux-amd64 ./cmd/mirante

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin
