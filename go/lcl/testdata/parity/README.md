# LCL parity fixtures

`cases.json` holds the expected output of the Python Layrz Compute Language engine for ~10,900 scripts. The Go test
`TestParityFixtures` (in `go/lcl/parity_test.go`) runs every case through `lcl.New(...).Perform()` and requires
**byte-identical** output. Cases flagged `nondeterministic` (NOW, RANDOM, RANDOM_INT) only have their shape and range
checked.

## Provenance

- Produced from the **pre-Go Python eval() engine**, SDK version **4.34.0**, on **2026-12-01**, with CPython 3.14.3
  (a few error texts, such as the division-by-zero messages, are CPython-version dependent).
- **Never hand-edit `cases.json`.** Change `cases.py` and regenerate.

## Files

| File | Purpose |
| --- | --- |
| `reference_core.py` | Frozen, verbatim copy of `python/layrz_sdk/lcl/core.py` (4.34.0). It stays here so the fixtures remain regenerable after the Python engine is replaced by the Go library. Do not edit it. |
| `cases.py` | The script corpus: every function, every error branch, operators, literals, strftime, REGEX and generated matrices. |
| `generate_fixtures.py` | Runs every case through `reference_core.LclCore` and writes `cases.json`. It also aborts if a deterministic case yields two different results. |
| `cases.json` | Generated output (`contexts` + `cases`). |

## Regenerating

```bash
cd python && uv run python -I ../go/lcl/testdata/parity/generate_fixtures.py
```

The generator imports `reference_core.py`, not `layrz_sdk.lcl`, so it works regardless of what the SDK ships.

## Not covered on purpose

Constructs the Go engine does not support are absent from the corpus (see the package documentation of `go/lcl`):
attribute access, subscripts, builtins, keyword arguments, `\N{...}` escapes, tuple/dict displays, printf-style `str %`
formatting with specifiers, look-around and back-references in REGEX, complex and bytes literals, f-strings, `%s` in
strftime (host timezone dependent in CPython) and identity tests (`is`) on numbers and strings.
