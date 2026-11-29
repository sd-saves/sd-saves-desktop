.PHONY: setup test build

setup:
	git config core.hooksPath .githooks
	@echo "Git hooks configured."

test:
	go test ./...

build:
	go build ./cmd/sd-saves/
