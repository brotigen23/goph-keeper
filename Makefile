.DEFAULT_GOAL := all

GO ?= go
BUILDDIR ?= bin
GOPH_KEEPER_ENV_FILE ?= .env
AUTH_DIR := backend/services/auth
SHARED_DIR := backend/services/shared

.PHONY: all build generate run test

all: build

build:
	$(MAKE) -C $(AUTH_DIR) build GO="$(GO)" BUILDDIR="$(abspath $(BUILDDIR))"

generate:
	$(MAKE) -C $(AUTH_DIR) generate GO="$(GO)"

run:
	GOPH_KEEPER_ENV_FILE="$(abspath $(GOPH_KEEPER_ENV_FILE))" $(MAKE) -C $(AUTH_DIR) run GO="$(GO)"

test:
	$(MAKE) -C $(AUTH_DIR) test GO="$(GO)"
	cd $(SHARED_DIR) && $(GO) test ./...
