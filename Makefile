.PHONY: setup test build arch

setup:
	git config core.hooksPath .githooks
	go install github.com/fe3dback/go-arch-lint@latest
	@echo "Git hooks and tools configured."

test:
	go test ./...

build:
	go build ./cmd/sd-saves/

arch:
	go-arch-lint check
