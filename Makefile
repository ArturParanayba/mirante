VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Identidade de assinatura do binário do Mac. Com uma identidade fixa, o macOS mantém as permissões
# (Acessibilidade, Automação) entre versões. Vazio: fica a assinatura ad hoc do Go. Veja docs/instalacao.md.
SIGN_ID ?= $(shell security find-identity -p codesigning 2>/dev/null | grep -q '"Mirante Local"' && echo "Mirante Local")

.PHONY: build test vet clean

build:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/mirante-darwin-arm64 ./cmd/mirante
	$(if $(SIGN_ID),codesign -f -s "$(SIGN_ID)" -i com.mirante.agent bin/mirante-darwin-arm64)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/mirante-linux-amd64 ./cmd/mirante

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin
