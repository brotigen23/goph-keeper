.DEFAULT_GOAL := run

GO ?= go
BUILDDIR ?= bin
WIRE_VERSION := v0.7.0
WIRE_DIR := internal/transport/http
WIRE_OUTPUT := $(WIRE_DIR)/wire_gen.go

.PHONY: build generate run test

build: generate
	$(GO) build -o "$(BUILDDIR)/auth" ./cmd

generate: $(WIRE_OUTPUT)

$(WIRE_OUTPUT): $(WIRE_DIR)/wire.go go.mod go.sum
	$(GO) run github.com/google/wire/cmd/wire@$(WIRE_VERSION) ./$(WIRE_DIR)

run: generate
	$(GO) run ./cmd

test: generate
	$(GO) test ./...

# TODO: Перенести CI в .github/workflows и добавить сборку, go test -race и проверку покрытия.
# Проверять оба модуля и покрытие всей системы не ниже 80%.
