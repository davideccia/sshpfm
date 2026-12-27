APP     := sshpfm
BIN     := build/bin
APP_DIR := $(BIN)/$(APP).app
VERSION := $(shell sed -n 's/^ *version: "\([^"]*\)".*/\1/p' build/config.yml | head -1)
WAILS   := wails3

# Matches the deployment target the darwin Taskfile builds with, so plain
# `go vet`/`go test` link without "built for newer macOS" warnings.
# Darwin only: gcc on Linux rejects -mmacosx-version-min and cgo fails.
ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET := 12.0
export CGO_CFLAGS  := -mmacosx-version-min=12.0
export CGO_LDFLAGS := -mmacosx-version-min=12.0
endif

.PHONY: help dev build build-mac build-mac-arm64 build-mac-amd64 \
        build-windows build-linux dmg appicon bindings check clean

help:
	@echo "$(APP) $(VERSION)"
	@echo "  make dev            live development build (Vite + hot reload)"
	@echo "  make build          macOS universal .app, ad-hoc signed  [default]"
	@echo "  make build-mac-arm64 / build-mac-amd64"
	@echo "  make build-windows  windows/amd64 .exe + NSIS installer"
	@echo "  make build-linux    linux/amd64 binary (Docker on non-Linux hosts)"
	@echo "  make dmg            package the macOS .app as a .dmg"
	@echo "  make appicon        regenerate build/appicon.png from brand/"
	@echo "  make bindings       regenerate frontend/bindings from the Go services"
	@echo "  make check          go vet + go test + frontend type-check and build"
	@echo "  make clean          remove build output and frontend/dist"

dev:
	$(WAILS) task dev

build: build-mac

# Universal so the same bundle runs on Apple Silicon and Intel. The darwin
# Taskfile ad-hoc signs the bundle: not a Developer ID, so it will not pass
# Gatekeeper on another machine, but it gives the bundle a stable identity so
# macOS keeps its keychain and network grants across rebuilds.
build-mac:
	$(WAILS) task darwin:package:universal

build-mac-arm64:
	$(WAILS) task darwin:package ARCH=arm64

build-mac-amd64:
	$(WAILS) task darwin:package ARCH=amd64

build-windows:
	$(WAILS) task windows:package ARCH=amd64

build-linux:
	$(WAILS) task linux:build ARCH=amd64

dmg: build-mac
	@rm -f $(BIN)/$(APP)-$(VERSION).dmg
	@rm -rf $(BIN)/dmg-staging
	@mkdir -p $(BIN)/dmg-staging
	@cp -R $(APP_DIR) $(BIN)/dmg-staging/
	@ln -s /Applications $(BIN)/dmg-staging/Applications
	hdiutil create -volname "$(APP)" -srcfolder $(BIN)/dmg-staging \
		-ov -format UDZO $(BIN)/$(APP)-$(VERSION).dmg
	@rm -rf $(BIN)/dmg-staging
	@echo "built $(BIN)/$(APP)-$(VERSION).dmg"

appicon:
	go run ./tools/appicon brand/logo-icon.png build/appicon.png

bindings:
	$(WAILS) generate bindings -clean=true -ts -i

# The frontend goes first: main.go embeds frontend/dist, which a clean
# checkout does not have, so go vet would fail before reaching the Go code.
check:
	cd frontend && npm run build
	go vet ./...
	go test ./...

clean:
	rm -rf $(BIN) frontend/dist .task
