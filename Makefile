GO ?= $(shell command -v go 2>/dev/null || echo /opt/homebrew/bin/go)
BINARY ?= sshpick
PREFIX ?= /usr/local

.PHONY: build test lint run install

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
