# Calculador de PLR — tarefas de desenvolvimento e de release.
# O CI usa estes mesmos alvos, então o que passa aqui passa lá.

BINARIO  := calculador-de-plr
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
GOFLAGS  := -trimpath
PLATAFORMAS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64
PORTA    ?= 8080

.DEFAULT_GOAL := ajuda
.PHONY: ajuda build testar cobertura lint wasm web servir dist limpar

ajuda: ## mostra esta ajuda
	@grep -E '^[a-z]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

build: ## compila a CLI para esta máquina
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARIO) .

testar: ## roda vet e os testes com detector de corrida
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./cmd/wasm
	go test -race ./...

cobertura: ## testes com relatório de cobertura
	go test -race -coverprofile=cobertura.out ./...
	go tool cover -func=cobertura.out | tail -1

lint: ## gofmt + golangci-lint
	@test -z "$$(gofmt -l .)" || (echo "gofmt pendente em:"; gofmt -l .; exit 1)
	golangci-lint run ./...

wasm: ## compila o núcleo para WebAssembly em web/
	GOOS=js GOARCH=wasm go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o web/plr.wasm ./cmd/wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js

web: wasm ## monta o site completo em web/ (pronto para o GitHub Pages)

servir: web ## serve a dashboard em http://localhost:$(PORTA)
	@echo "Dashboard em http://localhost:$(PORTA)"
	python3 -m http.server $(PORTA) --directory web

dist: ## gera os pacotes de release de todas as plataformas em dist/
	rm -rf dist && mkdir -p dist
	@set -e; for alvo in $(PLATAFORMAS); do \
		so=$${alvo%/*}; arq=$${alvo#*/}; ext=""; [ "$$so" = windows ] && ext=".exe"; \
		pasta="dist/$(BINARIO)_$${so}_$${arq}"; mkdir -p "$$pasta"; \
		echo "› $$so/$$arq"; \
		CGO_ENABLED=0 GOOS=$$so GOARCH=$$arq go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o "$$pasta/$(BINARIO)$$ext" .; \
		cp LICENSE README.md "$$pasta/"; \
		if [ "$$so" = windows ]; then (cd "$$pasta" && zip -q -9 "../$(BINARIO)_$${so}_$${arq}.zip" *); \
		else tar -czf "$$pasta.tar.gz" -C "$$pasta" .; fi; \
		rm -rf "$$pasta"; \
	done
	cd dist && (sha256sum *.tar.gz *.zip 2>/dev/null || shasum -a 256 *.tar.gz *.zip) > checksums.txt
	@ls -lh dist

limpar: ## remove o que foi gerado
	rm -rf dist $(BINARIO) $(BINARIO).exe cobertura.out web/plr.wasm web/wasm_exec.js
