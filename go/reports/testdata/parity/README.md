# Report parity fixtures

Text fixtures that prove the Go report engine (`go/reports`) behaves like the Python one
(`python/layrz_sdk/entities/report`). Every expected value in this directory was produced by the **real Python
exporter**. **Never edit a `.expected.json` or `.xlsxdump.json` by hand**: if one is wrong, fix the Python exporter or
the case and regenerate. A hand-edited expectation defeats the purpose of the fixtures.

## Regenerating

```sh
cd python && uv run python -I ../go/reports/testdata/parity/generate_fixtures.py
```

The generator only imports and runs the existing exporter (it creates or modifies nothing under `python/`), writes the
temporary workbooks to a temp directory, and is deterministic: running it twice yields byte-identical files. Add
`--compact-rows-xlsx PATH` (or set `LAYRZ_PARITY_COMPACT_ROWS_XLSX`) to also keep the raw workbook of `compact_rows`
(see the last section).

Files: `generate_fixtures.py` (driver), `cases.py` (the report of every case, built with the Python models),
`xlsx_dump.py` (the XLSX reader that produces the dump), `check_xlsx.py` (the cross-check mode below).

## Files per case

For each `<case>`:

| File | Content |
|---|---|
| `<case>.definition.json` | Input: `{"name": str, "pages": [ReportPage]}`, each page in Python `model_dump(mode='json')` shape. |
| `<case>.expected.json` | `json.dumps(report.export(path, ReportFormat.JSON), ensure_ascii=False, indent=2)` |
| `<case>.xlsxdump.json` | Semantic dump of the workbook produced by `report.export(path, ReportFormat.MICROSOFT_EXCEL)` |

All files are UTF-8, indented with 2 spaces and end with a newline.

### Cases

`flat_types`, `grouped_headers_freeze`, `no_headers`, `compact_rows`, `locked_cell`, `formulas_and_urls`,
`conversions`, `zero_pages`, `dark_colors`, `wide_and_empty`, and the ten worked examples of the shared sheet-naming
rule, one report each because their page names would collide inside a single report:
`sheet_names_e01` ... `sheet_names_e10` (E1 ... E10).

The sheet-naming rule both engines follow: clean the page name (first 20 characters; keep letters, digits, space, `_`,
`-`); if the result is empty use `Sheet<position>`; if the name is taken (case-insensitive, compared with `str.lower()`)
append `_2`, `_3`, ... until unique; the final name must fit within 31 UTF-16 code units, trimming the name before the
suffix.

`wide_and_empty` has a column wider than 255. Python writes the width unchanged while excelize caps it at 255; this is a
whitelisted Go deviation (clamp). The same applies to column `A` of sheet `Tokens` of `formulas_and_urls`, whose
2100-character URL cell still counts for the width (`2100 * 1.2 = 2520`).

## Definition files

Each page has exactly the fields `name`, `headers`, `header_rows`, `rows`, `freeze_header`. A header has `content`,
`color`, `align`, `bold`, `colspan`, `rowspan`. A row has `content` (cells) and `compact`. A cell has `content`, `color`,
`text_color` (always `null`), `align`, `data_type`, `datetime_format`, `currency_symbol`, `bold`, `lock`. Enum values are
lowercase (`align`: `left`/`center`/`right`/`justify`; `data_type`: `str`/`int`/`float`/`datetime`/`bool`/`currency`).

For a page built with `header_rows`, the Python model also mirrors the bottom-most header of every column into `headers`
(so both are present, as `model_dump` emits them).

**Numbers keep their literal form** (`1.0`, `1e+16`, `1e-05`, `0.30000000000000004`): decode with `json.Number`/
`UseNumber` and do not round-trip them through `float64` before applying the conversion rules.

### DATETIME convention

A cell is a datetime cell when `data_type == "datetime"`. Its `content` is then an **RFC 3339 string with an offset**
(`2024-03-09T07:05:04.123456+02:00`, or `...Z` for UTC) and must be converted to a `datetime`/`time.Time` **before**
exporting (the generator does it with `datetime.fromisoformat`, which keeps the offset). Fractional seconds are present
only when non-zero. A datetime cell whose `content` is not a string is not produced by any case. Every other cell keeps
its JSON value as is.

## Expected JSON

The Python JSON export. A DATETIME cell's `content` is `datetime.timestamp()` (float seconds), `data_type` is the
uppercase enum name (`STR`, `DATETIME`, ...), `header_rows` only appears for pages that declare it.

## XLSX dump schema

```json
{"sheets": [{
  "name": "...", "freeze_rows": 0, "protected": false,
  "merges": ["A1:A2"],
  "columns": {"A": 5.570312},
  "rows": {"3": {"hidden": true, "outline_level": 1}},
  "cells": {"A1": {"type": "string|number|bool|formula|blank", "value": "...", "formula": "1+1", "array": false,
                   "hyperlink": "http://x.com#anchor",
                   "style": {"font_name": "Calibri", "font_size": 11, "bold": false, "font_color": "000000",
                             "fill": "FFFFFF", "h_align": "left", "v_align": "center", "border": "thin",
                             "num_fmt": "General"}}}
}]}
```

- `sheets` follow workbook order. `freeze_rows` is the `ySplit` of a frozen pane (0 when none). `protected` is
  `<sheetProtection sheet="1">`.
- `merges` are sorted by first row, then first column. `columns` is every `<col>` entry expanded to single letters, widths
  rounded to 6 decimals. `rows` only lists rows that are hidden or have an outline level (1-based row number as string);
  the `collapsed` attribute is not part of the schema.
- Cell keys: `type` and `style` are always present. `value` exists for `string`/`number`/`bool`. `formula` (without the
  leading `=` or the braces) and `array` exist only for `formula`; no cached value is dumped. `hyperlink` exists only
  when the cell has one: external links are `target` or `target#anchor`, internal ones the bare location. A hyperlink cell
  still has its text as `value`. The target is the stored one, so `http://x.com/a b` is dumped as `http://x.com/a%20b`.
- Numbers: integral values are written without a fractional part (`3`, not `3.0`); compare as float64.
- A cell is listed if it has a value, a formula or a non-default style. Cells covered by a merge are listed with their own
  style, because the exporter styles them. A cell the exporter leaves completely empty (for example a URL over 2079
  characters) is absent.
- `style` values: colours are uppercase `RRGGBB`; `border` is `thin` only if all four sides are thin (`none` if no side
  has a border); `fill` is `null` when there is no solid fill; `h_align`/`v_align` are the stored alignment names.

## Optional raw workbook of `compact_rows`

By default the generator keeps no workbook. Pass `--compact-rows-xlsx PATH` (or set `LAYRZ_PARITY_COMPACT_ROWS_XLSX`) to
copy the **raw, unencrypted** workbook that Python generated for `compact_rows` to `PATH`, for manual inspection (for
example `soffice --headless --convert-to xlsx` to check the row outline on Python's own output). It is not part of the
repository and contains a timestamp inside the package, so it is not byte-reproducible (the fixtures are).

## Cross-checking the Go workbooks

The Go tests compare cells through their own reader. As an independent check, the workbooks written by the Go engine
can be loaded with openpyxl and compared against the committed `.xlsxdump.json` files:

```sh
cd go && LAYRZ_PARITY_XLSX_DIR=<dir> go test ./reports/ -run TestWriteMatchesParityFixtures
cd python && uv run python -I ../go/reports/testdata/parity/generate_fixtures.py --check-xlsx-dir <dir>
```

The first command makes the Go test write `<dir>/<case>.xlsx` for every case. The second one dumps each workbook with
the same dumper that produced the fixtures (`xlsx_dump.py`) and compares it with `<case>.xlsxdump.json`. In this mode
nothing is written to the repository and no fixture is regenerated.

- A workbook openpyxl cannot load fails the case, reported with the exception text.
- A missing `<case>.xlsx` fails the case; extra files in the directory are ignored.
- Differences are printed per case (sheet, cell or attribute, expected vs actual), at most 10 per case. Numbers are
  compared as floats; widths are rounded to 6 decimals by the dumper.
- Exactly two differences are tolerated (`CLAMPED_COLUMNS` in `check_xlsx.py`): the width of column `A` of sheet `Wide`
  in `wide_and_empty` and of column `A` of sheet `Tokens` in `formulas_and_urls`. Python writes a width above Excel's
  maximum there and Go clamps it to 255, so the Go value must be exactly 255. Any other value fails.
- The last line is `N cases, M failed`; the exit status is 0 only when every case matches.
