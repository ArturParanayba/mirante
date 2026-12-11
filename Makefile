VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/ArturParanayba/mirante/internal/agent.Version=$(VERSION)

# Identidade de assinatura do binário do Mac. Com uma identidade fixa, o macOS mantém as permissões
# (Acessibilidade, Automação) entre versões. Vazio: fica a assinatura ad hoc do Go. `mirante sign` cria a identidade.
SIGN_ID ?= $(shell security find-identity -p codesigning 2>/dev/null | grep -q '"Mirante Local"' && echo "Mirante Local")

.PHONY: build release test vet clean

build:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/mirante-darwin-arm64 ./cmd/mirante
	$(if $(SIGN_ID),codesign -f -s "$(SIGN_ID)" -i com.mirante.agent bin/mirante-darwin-arm64)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/mirante-linux-amd64 ./cmd/mirante

# Os quatro binários publicados nas versões, com as somas SHA-256 (sem assinatura: o install.sh assina no Mac).
release:
	rm -rf dist && mkdir -p dist
	for t in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do \
	  GOOS=$${t%/*} GOARCH=$${t#*/} CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/mirante-$${t%/*}-$${t#*/} ./cmd/mirante || exit 1; \
	done
	cd dist && (sha256sum mirante-* 2>/dev/null || shasum -a 256 mirante-*) > SHA256SUMS

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin dist
