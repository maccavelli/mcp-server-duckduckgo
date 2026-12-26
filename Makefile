MOD_VERSION := 1.27.5
BINARY_NAME=mcp-server-duckduckgo
DIST_DIR=dist
GIT_VERSION=$(shell git describe --tags --always --dirty 2>/dev/null)
VERSION?=$(GIT_VERSION)
# BUILD_KIND is "release" only for a tag build; the release workflow passes it
# explicitly. A local build stays "local" even when `git describe` resembles a
# tag, so self-update refuses to replace it without --force (MADR 0005).
# The linker symbols are buildinfo.version and buildinfo.kind, and kind
# release counts only when VERSION is a release tag.
BUILD_KIND?=local
# Prefer the user's Go toolchain install (go install ...), then PATH.
# On Windows, go env GOPATH has backslashes (bash eats them) and the binary is
# golangci-lint.exe, so convert to slashes and add the suffix (MADR 0022).
GOPATH_BIN     := $(subst \,/,$(shell go env GOPATH))/bin
EXE_SUFFIX     :=
ifeq ($(OS),Windows_NT)
  EXE_SUFFIX := .exe
endif
GOLANGCI_LINT  ?= $(GOPATH_BIN)/golangci-lint$(EXE_SUFFIX)
GO_SHARED      ?= ../go-shared
FLEET_LINT_CFG := .golangci.yml

# Recipes need bash (for pipefail) and grep, diff, cp and mv. On Windows
# that is Git's bash, and Git's usr/bin goes on PATH because Git bash does
# not put its coreutils there when make starts it from PowerShell. Set
# GIT_BASH if Git is installed elsewhere. Every other host uses /bin/bash.
ifeq ($(OS),Windows_NT)
  GIT_BASH ?= C:/PROGRA~1/Git/usr/bin/bash.exe
  SHELL := $(GIT_BASH)
  export PATH := $(dir $(GIT_BASH)):$(PATH)
else
  SHELL := /bin/bash
endif
.SHELLFLAGS := -eu -o pipefail -c

.PHONY: all build clean test run install version build-all linux darwin-arm64 windows-amd64 help fmt vet lint vendor check-records markdownlint fmt-check mod-check disclosure-check vuln verify pre-add-check

all: help build-all

build: ## Compiles the Go application for the local OS/Arch
	@mkdir -p $(DIST_DIR)
	@CGO_ENABLED=0 go build -trimpath -tags netgo -ldflags "-extldflags '-static' -s -w -X github.com/maccavelli/go-selfupdate-lib/buildinfo.version=$(VERSION) -X github.com/maccavelli/go-selfupdate-lib/buildinfo.kind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ./cmd/$(BINARY_NAME)

build-all: linux darwin-arm64 windows-amd64 ## Compiles for multiple platforms

linux: ## Compiles for Linux AMD64
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -tags netgo -ldflags "-extldflags '-static' -s -w -X github.com/maccavelli/go-selfupdate-lib/buildinfo.version=$(VERSION) -X github.com/maccavelli/go-selfupdate-lib/buildinfo.kind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/$(BINARY_NAME)

darwin-arm64: ## Compiles for macOS ARM64
	@mkdir -p $(DIST_DIR)
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w -X github.com/maccavelli/go-selfupdate-lib/buildinfo.version=$(VERSION) -X github.com/maccavelli/go-selfupdate-lib/buildinfo.kind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/$(BINARY_NAME)

windows-amd64: ## Compiles for Windows AMD64
	@mkdir -p $(DIST_DIR)
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -X github.com/maccavelli/go-selfupdate-lib/buildinfo.version=$(VERSION) -X github.com/maccavelli/go-selfupdate-lib/buildinfo.kind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/$(BINARY_NAME)

clean: ## Removes all build artifacts
	rm -rf $(DIST_DIR)

test: ## Runs all tests with verbose output
	go test -v ./...

fmt: ## Formats all Go source files
	go fmt ./...

vet: ## Runs go vet on the project
	go vet ./...

lint: ## Runs golangci-lint from $(go env GOPATH)/bin (override with GOLANGCI_LINT=)
	@if [ ! -x "$(GOLANGCI_LINT)" ]; then \
		echo "golangci-lint not found at $(GOLANGCI_LINT)"; \
		echo "Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run -c $(FLEET_LINT_CFG) ./...

vendor: ## Re-vendor dependencies
	go mod vendor
	go mod tidy

run: build ## Builds and executes the local binary
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	$$BIN_NAME

install: build ## Copies the local binary to ~/.local/bin/
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	INSTALL_PATH=$(HOME)/.local/bin/$(BINARY_NAME) ; \
	if [ -f "$$INSTALL_PATH" ]; then mv "$$INSTALL_PATH" "$$INSTALL_PATH.old"; fi ; \
	cp $$BIN_NAME $$INSTALL_PATH ; \
	rm -f "$$INSTALL_PATH.old" ; \
	echo "Installed $(BINARY_NAME) to ~/.local/bin/"

version: build ## Displays the version of the local binary
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	$$BIN_NAME --version

help: ## Displays this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

check-records: ## Validate record names, pairing, frontmatter, and doc links
	python3 scripts/check_records.py --check-all

markdownlint: ## Lint Markdown with the fleet record profile
	npx --yes markdownlint-cli2@0.23.2

fmt-check: ## Checks Go formatting without rewriting files
	@if ! git ls-files -- '*.go' | grep -q .; then \
	  echo "fmt-check: no tracked Go files"; \
	  exit 1; \
	fi; \
	unformatted="$$(git ls-files -z -- '*.go' | xargs -0 gofmt -l)"; \
	status=$$?; \
	if [ "$$status" -ne 0 ]; then \
	  echo "gofmt failed"; \
	  exit "$$status"; \
	fi; \
	if [ -n "$$unformatted" ]; then \
	  echo "gofmt found unformatted files:"; \
	  printf '%s\n' "$$unformatted"; \
	  exit 1; \
	fi

mod-check: ## Verifies module tidiness and downloaded module checksums
	go mod tidy -diff
	go mod verify

disclosure-check: ## Scans tracked text for real user-home paths (go-shared 0003)
	python3 "$(GO_SHARED)/scripts/check_disclosure.py" --repo .

vuln: ## Reports reachable vulnerabilities with govulncheck v1.10.0
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

verify: mod-check fmt-check lint vet test vuln check-records markdownlint disclosure-check ## Runs the local and CI quality checks

pre-add-check: ## Runs the pre-add checks (gofmt, golangci-lint, vet, test, govulncheck) on staged FILES=...
	@bash scripts/go-precheck.sh $(FILES)
