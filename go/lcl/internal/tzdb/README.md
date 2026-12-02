# tzdb

Embedded IANA time zone database used by the Go LCL engine (`UNIX_TO_STR`, `STR_TO_UNIX` and every other function
that takes a zone name).

## Why not `time/tzdata`

Go's embedded database (and the `zoneinfo.zip` shipped with the Go toolchain) is built with backzone data, so
`Europe/Amsterdam` has its own pre-1970 history (`AMT`). The Python `tzdata` package, which the Python reference
engine uses, is built without backzone (`Europe/Amsterdam` is a link to Brussels, `WET`). To keep Go and Python
output identical on hosts without system zoneinfo, `tzdb.Load` looks at the host zoneinfo directories first and then
falls back to `zoneinfo.zip`, which is generated from the Python `tzdata` package.

## Contents

- `zoneinfo.zip`: one TZif file per zone name (same layout as Go's ZONEINFO zips). Generated.
- `VERSION`: the `tzdata` package version and IANA release the zip was built from. Generated.
- `generate_zoneinfo.py`: the generator.

## Regenerating

```bash
cd python && uv run python -I ../go/lcl/internal/tzdb/generate_zoneinfo.py
```

The output is byte-stable: running it twice with the same `tzdata` version produces identical files.

**Never hand-edit `zoneinfo.zip` or `VERSION`.** Regenerate them whenever the `tzdata` version pinned in
`python/uv.lock` changes, then run `make -C go checks`.

The Python sdist embeds this directory (see `python/setup.py`), so a regenerated zip ships automatically.
