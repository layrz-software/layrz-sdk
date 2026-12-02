.PHONY: run
run:
	go run cmd/main.go

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: format
format:
	golangci-lint-v2 fmt ./...

.PHONY: tests
tests:
	go test ./... -v -cover

.PHONY: lint
lint:
	golangci-lint-v2 run ./...

.PHONY: checks
checks:
	@echo "Running pre-commit checks..."
	@# 1. Checking code formatting
	$(MAKE) format
	@# 2. Running linter
	$(MAKE) lint
	@# 3. Running tidy
	@echo "Checking if go.mod is tidy..."
	@cp go.mod go.mod.tmp
	@cp go.sum go.sum.tmp
	@go mod tidy
	@if ! cmp -s go.mod go.mod.tmp || ! cmp -s go.sum go.sum.tmp; then \
		echo "Error: go.mod or go.sum were modified by 'go mod tidy'."; \
		mv go.mod.tmp go.mod; \
		mv go.sum.tmp go.sum; \
		exit 1; \
	fi
	@rm go.mod.tmp go.sum.tmp
	@# 4. Running tests
	$(MAKE) tests
	@echo "All pre-commit checks passed."

GOOS_NAME := $(shell go env GOOS)
ifeq ($(GOOS_NAME),darwin)
CABI_EXT := dylib
else ifeq ($(GOOS_NAME),windows)
CABI_EXT := dll
else
CABI_EXT := so
endif

# Output path of the C shared library (override with `make cabi OUT=...`).
OUT ?= build/liblayrz_lcl.$(CABI_EXT)

.PHONY: cabi
cabi:
	@mkdir -p $(dir $(OUT))
	CGO_ENABLED=1 go build -buildmode=c-shared -trimpath -ldflags "-s -w" -o $(OUT) ./cabi
