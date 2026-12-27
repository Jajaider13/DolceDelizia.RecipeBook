.PHONY: help run dev test check desktop desktop-open desktop-build desktop-build-mac desktop-build-windows desktop-installer-windows desktop-build-all

APP_MAIN ?= ./cmd/api/main.go
export PATH := $(HOME)/go/bin:$(PATH)

ifneq (,$(wildcard ./.env))
	include .env
	export
endif

help: ## Muestra todos los comandos disponibles
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

run: ## Arranca la API local con SQLite en 127.0.0.1:8080 (sin Docker)
	go run $(APP_MAIN)

dev: ## Levanta backend (127.0.0.1:8080) + frontend Vite (localhost:5173) juntos en local
	@bash -c 'trap "kill 0" EXIT INT TERM; \
		go run $(APP_MAIN) & \
		cd desktop/frontend && npm run dev'

test: ## Ejecuta los tests del backend (SQLite embebido + imágenes)
	go test -v -race ./...

check: ## Ejecuta toda la suite de calidad (Go tests -race, vet, lint, frontend tests, build y Design System)
	go test -race ./...
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "ℹ️  golangci-lint no instalado localmente (se ejecuta en CI)"; fi
	cd desktop/frontend && npm test && npm run lint && npx tsc --noEmit && npm run build
	./scripts/check-design-system.sh

desktop: ## Levanta la app de escritorio Wails en modo desarrollo (todo embebido)
	cd desktop && wails dev

desktop-open: ## Compila y abre la app nativa DolceDelizia.app en macOS
	cd desktop && wails build && open build/bin/DolceDelizia.app

desktop-build: ## Compila el binario nativo autocontenido de la app de escritorio
	cd desktop && wails build

desktop-build-mac: ## Compila la app para macOS (universal: Intel + Apple Silicon)
	cd desktop && wails build -platform darwin/universal -clean

desktop-build-windows: ## Compila la app para Windows (amd64 .exe autocontenido)
	cd desktop && wails build -platform windows/amd64 -skipbindings -clean

desktop-installer-windows: ## Compila el instalador NSIS de Windows (.exe con WebView2 y accesos directos)
	cd desktop && wails build -platform windows/amd64 -nsis -skipbindings -clean

desktop-build-all: desktop-build-mac desktop-build-windows ## Compila para macOS y Windows
