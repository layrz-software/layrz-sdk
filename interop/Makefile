# Manual cross-language report check. Not part of `make checks`, the pre-commit hook or CI.
# Run as `make -C interop <target>` from the repository root.
# LAYRZ_INTEROP_PASSWORD, when set in the environment, is inherited by every recipe.

OUT := $(CURDIR)/out

.PHONY: go python all compare clean

go:
	mkdir -p $(OUT)
	cd go && go run . $(OUT)

python:
	mkdir -p $(OUT)
	cd ../python && uv run python -I ../interop/python/main.py $(OUT)

all: go python

compare:
	cd ../python && uv run python -I ../interop/compare/main.py $(OUT)

clean:
	rm -rf $(OUT)
