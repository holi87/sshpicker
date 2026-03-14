GO ?= $(shell command -v go 2>/dev/null || echo /opt/homebrew/bin/go)
SWIFT ?= swift
BINARY ?= sshpick
PREFIX ?= /usr/local

.PHONY: build test lint run install gui-build gui-run

build:
	$(GO) build -o bin/$(BINARY) ./cmd/sshpick

test:
	$(GO) test ./...

lint:
	$(GO) vet ./...

run:
	$(GO) run ./cmd/sshpick

install: build
	mkdir -p $(PREFIX)/bin
	cp bin/$(BINARY) $(PREFIX)/bin/$(BINARY)

gui-build:
	$(SWIFT) build --package-path macos/SSHPickApp -c release

gui-run:
	$(SWIFT) run --package-path macos/SSHPickApp
