.DEFAULT_GOAL := all

GO ?= go
BUILDDIR ?= bin
AUTH_DIR := backend/services/auth
SHARED_DIR := backend/services/shared

.PHONY: all build generate run test

all: build

build:
	$(MAKE) -C $(AUTH_DIR) build GO="$(GO)" BUILDDIR="$(abspath $(BUILDDIR))"

generate:
	$(MAKE) -C $(AUTH_DIR) generate GO="$(GO)"

run:
	$(MAKE) -C $(AUTH_DIR) run GO="$(GO)"

test:
	$(MAKE) -C $(AUTH_DIR) test GO="$(GO)"
	cd $(SHARED_DIR) && $(GO) test ./...
