## ──────────────────────────────────────────────────────────────────────────────
##  watchsync Makefile
##  Targets: build  build-all  test  test-race  vet  lint  clean  help
## ──────────────────────────────────────────────────────────────────────────────

BINARY      := watchsync
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS     := -s -w -X main.version=$(VERSION)
GO          := go
GOFLAGS     :=
DIST        := dist

## Platforms for cross-compilation
PLATFORMS   := linux/amd64 linux/arm64 windows/amd64

.PHONY: all build build-all test test-race vet lint clean help

all: vet test build

## ── Local build (current OS/ARCH) ────────────────────────────────────────────
build:
	@echo ">> Building $(BINARY) ($(shell go env GOOS)/$(shell go env GOARCH)) …"
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY)$(if $(filter windows,$(shell go env GOOS)),.exe,) ./

## ── Cross-compile for all platforms ─────────────────────────────────────────
build-all: $(addprefix _build/,$(PLATFORMS))

_build/%:
	$(eval GOOS   := $(word 1,$(subst /, ,$*)))
	$(eval GOARCH := $(word 2,$(subst /, ,$*)))
	$(eval EXT    := $(if $(filter windows,$(GOOS)),.exe,))
	@echo ">> Building $(GOOS)/$(GOARCH) …"
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
		$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/$(BINARY)-$(GOOS)-$(GOARCH)$(EXT) ./

## ── Tests ────────────────────────────────────────────────────────────────────
test:
	@echo ">> Running tests …"
	$(GO) test ./... -count=1 -timeout 60s

test-race:
	@echo ">> Running tests with -race …"
	$(GO) test ./... -count=1 -race -timeout 60s

## ── Static analysis ──────────────────────────────────────────────────────────
vet:
	@echo ">> go vet …"
	$(GO) vet ./...

lint:
	@echo ">> golangci-lint …"
	golangci-lint run ./...

## ── Clean ────────────────────────────────────────────────────────────────────
clean:
	@echo ">> Cleaning …"
	$(GO) clean
	rm -rf $(DIST) $(BINARY) $(BINARY).exe coverage.out

## ── Help ─────────────────────────────────────────────────────────────────────
help:
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "  build       Build for current OS/ARCH"
	@echo "  build-all   Cross-compile for linux/amd64, linux/arm64, windows/amd64"
	@echo "  test        Run all unit tests"
	@echo "  test-race   Run all unit tests with race detector"
	@echo "  vet         Run go vet"
	@echo "  lint        Run golangci-lint (must be installed)"
	@echo "  clean       Remove build artifacts"
	@echo ""
