# tzdb

Embedded IANA time zone database used by the Go LCL engine (`UNIX_TO_STR`, `STR_TO_UNIX` and every other function
that takes a zone name).

## Lookup order

`tzdb.Load` resolves a zone from the embedded `zoneinfo.zip` first. Only a zone name that is missing from the
embedded data is looked up in the host zoneinfo directories (`ZONEINFO`, `/usr/share/zoneinfo`, ...). A name found
nowhere returns an error wrapping `ErrNotFound`.

## Why embedded first, and why not `time/tzdata`

The results must not depend on the host. Go's embedded database (and the `zoneinfo.zip` shipped with the Go
toolchain) is built with backzone data, and so is the `tzdata` package of Debian and Ubuntu, so `Europe/Amsterdam`
has its own pre-1970 history (`AMT`) there. The Python `tzdata` package, which the Python reference engine uses, is
built without backzone (`Europe/Amsterdam` is a link to Brussels, `WET`). Reading the host first made parity case
1175 fail on Ubuntu runners. The embedded zip is generated from the Python `tzdata` package, and rules update by
regenerating it in an SDK release, never through the host.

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
