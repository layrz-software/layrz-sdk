# Parity fixtures

Golden JSON fixtures generated from the Python `layrz_sdk` **4.2.11** (the version used in production
by layrz-kafka-devices-service). The Go SDK tests in `go/entities` read them to prove Go behaves like Python.

Regenerate from the repository root (never use the repo's own `python/` package):

```sh
/home/mochi/Projects/layrz-kafka-devices-service/.venv/bin/python -I interop/parity/generate.py
```

The script aborts unless `layrz-sdk == 4.2.11` is installed. Output lands in
`go/entities/testdata/parity/`: `device`, `device_message`, `asset`, `asset_message`, `modbus_wait`
(`*.golden.json`) and `meta.json` (python / layrz_sdk / shapely versions).

Each case is `{"name", "input", "ok", "output", "error"}`. On failure `ok` is false, `output` null and
`error` is `<ExceptionClass>: <first line of message>`. Cases that depend on `now()` carry
`"nondeterministic_fields"`; those fields must not be compared.
