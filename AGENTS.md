# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Layrz SDK is a multi-language monorepo (Python + Go) providing shared data models, enums, and utilities for the Layrz IoT platform. The Python and Go SDKs maintain entity parity — same structures, naming, and JSON serialization contracts across both languages.

## Build & Test Commands

```bash
# Run ALL checks (both languages) — also runs as pre-commit hook
make checks

# Python only (from repo root)
make -C python checks          # ruff lint + ty type check + pytest

# Go only (from repo root)
make -C go checks              # format + lint + tidy check + tests

# Individual commands
# Python
cd python && uv run ruff check             # lint
cd python && uv run ty check               # type check
cd python && uv run pytest ./tests/ --disable-warnings  # tests
cd python && uv run pytest ./tests/test_lcl.py -k "test_name"  # single test

# Go
cd go && golangci-lint-v2 run ./...        # lint
cd go && golangci-lint-v2 fmt ./...        # format
cd go && go test ./... -v                  # tests
cd go && go test ./entities/ -v -run TestName # single test
cd go && go mod tidy                       # tidy deps
```

Setup: `make install-hooks` to enable pre-commit hooks. Python uses `uv` for package management (`uv sync` to install deps).

### Generated Fixtures (Go reports)

The parity fixtures under `go/reports/testdata/parity/` are produced by the Python exporter and must never be hand-edited. Regenerate them with:

```bash
cd python && uv run python -I ../go/reports/testdata/parity/generate_fixtures.py
```

### Generated Data (Go time zones)

The embedded time zone database `go/lcl/internal/tzdb/{zoneinfo.zip,VERSION}` is built from the Python `tzdata` package pinned in `python/uv.lock` and must never be hand-edited. Regenerate it whenever that pin changes:

```bash
cd python && uv run python -I ../go/lcl/internal/tzdb/generate_zoneinfo.py
```

Lookup order: `tzdb.Load` reads the embedded zip first and consults the host zoneinfo only for zones missing from the embedded data. Debian/Ubuntu's system `tzdata` is built with backzone (for example `Europe/Amsterdam` is `AMT` before 1970, not `WET`), so results must not depend on the host; time zone rules are updated by regenerating the zip in an SDK release.

### Generated Code (Dart)

The Dart icon registry (`dart/lib/src/icons/{classes,mapping}.g.dart`) is generated from Material Design Icons. Regenerate when MDI updates:

```bash
make -C dart icons
```

These generated files are produced by `dart/tool/generate_icons.dart` and must never be hand-edited. They are exempt from the repository's ~400-line file size limit.

## Architecture

### Repository Layout

- `python/` — Python SDK (published to PyPI as `layrz-sdk`)
- `go/` — Go SDK (module `github.com/layrz-software/layrz-sdk/go/v4`)
- `interop/` — Manual cross-language report check: Go and Python programs that export the same report, plus a compare step. Not part of `make checks` or CI; see `interop/README.md`.
- `.github/workflows/` — CI (PR checks) and CD (tag-based PyPI + GitHub release)

### Python SDK (`python/layrz_sdk/`)

- **`entities/`** — 100+ Pydantic BaseModel classes for Layrz platform objects (assets, devices, sensors, geofences, telemetry messages, charts, broadcasts, modbus, operations, reports, etc.). Each entity uses `model_config = ConfigDict(populate_by_name=True)` with `Field(alias=...)` to support both snake_case Python and camelCase JSON.
- **`lcl/`** — Layrz Compute Language interpreter (`LclCore`). A domain-specific expression language for telemetry scripting with operations like `GET_PARAM`, `GET_SENSOR`, `CONSTANT`, `COMPARE`, `MATH`, etc.
- **`helpers/`** — Utilities: UUIDv7 composition/extraction (`uuid.py`), color conversion (`color.py`).
- **`decorators/`** — `func_timing` decorator for async/sync function timing.
- **`constants.py`** — Shared constants (`UTC` timezone, `REJECTED_KEYS`).

### Go SDK (`go/`)

- **`entities/`** — Go struct equivalents of Python entities with JSON struct tags. Tests are co-located as `*_test.go` files.
- **`enums/`** — String-based enum types (asset operation modes, broadcast status, trigger kinds, etc.).
- **`types/`** — Custom marshaling wrappers for Time, Duration, Unix timestamps, UUID. Tests are co-located as `*_test.go` files.
- **`reports/`** — Report engine: models, header layout, and JSON and XLSX export on excelize, with pure Python/xlsxwriter-emulation helpers under `reports/internal/`.

### Cross-Language Patterns

When adding or modifying an entity, update both Python and Go to maintain parity. Python entities use Pydantic v2 with field aliases; Go entities use JSON struct tags. Both must serialize to the same JSON shape.

## Code Style

### Python
- **2-space indentation**, 120 char line length
- Single quotes for strings
- Full type annotations required (Python 3.13+)
- Ruff handles linting and formatting (config in `pyproject.toml`)
- `ty` for type checking

### Go
- Go 1.27+
- `golangci-lint-v2` with strict linter set (see `.golangci.yaml`)
- `gofmt` + `goimports` for formatting
