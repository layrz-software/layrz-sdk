# Report interop check

A manual test bench for the report engines. A Go program and a Python script each build the **same** report through
their language's public report API and write it to disk: a plain XLSX, a password-protected XLSX and a JSON export.
A compare tool then checks that both engines produced equivalent output, and you open the XLSX files in Microsoft Excel
with the checklist below.

This folder is **not** part of `make checks`, the pre-commit hook or CI. Nothing here runs unless you run it.

## Layout

```
interop/
  Makefile      run targets
  README.md     this file
  .gitignore    ignores out/, __pycache__/ and the stray go/go binary
  go/           Go module: generator only (interop/go/main.go and friends)
  python/       Python generator only (interop/python/main.py and friends)
  compare/      Python compare tool only (interop/compare/main.py)
  out/          generated output, git-ignored, never committed
```

## Prerequisites

- Go 1.27 or newer.
- [`uv`](https://docs.astral.sh/uv/). Run `uv sync` once inside `python/` so the SDK and its dependencies are installed.
- GNU make.

## Running

From the repository root:

| Target | What it does |
|---|---|
| `make -C interop go` | Builds the report with the Go engine and writes the three `go_*` files. |
| `make -C interop python` | Builds the report with the Python engine and writes the three `python_*` files. |
| `make -C interop all` | Runs `go` then `python`. |
| `make -C interop compare` | Compares the two sets of files. Run it after `all`. |
| `make -C interop clean` | Deletes `interop/out/` and nothing else. |

The raw commands behind the targets, with `OUT` being the absolute path of `interop/out`:

```bash
# go
mkdir -p "$OUT" && cd interop/go && go run . "$OUT"

# python
mkdir -p "$OUT" && cd python && uv run python -I ../interop/python/main.py "$OUT"

# compare
cd python && uv run python -I ../interop/compare/main.py "$OUT"
# or, from the repository root
uv run --project python python -I interop/compare/main.py "$OUT"
```

Every program takes the output directory as its first argument. The two generators create it if it is missing, print
one line per file written, and exit non-zero with a message on stderr on any error. The compare tool requires the
directory to exist (see its exit statuses below).

## Output files

All six land in `interop/out/`:

| File | Content |
|---|---|
| `go_report.xlsx` | Plain workbook written by the Go engine |
| `go_report_protected.xlsx` | Password-protected workbook written by the Go engine |
| `go_report.json` | JSON export from the Go engine |
| `python_report.xlsx` | Plain workbook written by the Python engine |
| `python_report_protected.xlsx` | Password-protected workbook written by the Python engine |
| `python_report.json` | JSON export from the Python engine |

The names are fixed. Both engines append a millisecond timestamp to the files they export, so each program calls the
real exporter and then renames the result to the fixed name above. Running the targets again replaces the files.

## Password

The protected workbooks use the password `layrz-interop`. Set `LAYRZ_INTEROP_PASSWORD` in the environment to use another
one; it is honoured by the Go program, the Python program and the compare tool, so keep it the same across a run:

```bash
LAYRZ_INTEROP_PASSWORD=other-pass make -C interop all compare
```

An unset or empty variable falls back to `layrz-interop` (an empty password would silently produce an unencrypted
file). This is a documented test value, not a secret: it protects nothing and is meant to be read here.

## What the report contains

The report is named `Layrz interop report` and has nine sheets, in this order:

| # | Sheet name | Page name | Purpose |
|---|---|---|---|
| 1 | `Data types` | `Data types` | Text, integer, float, date, custom date format, boolean and currency columns; one styled row (alignment, bold, colours); frozen header. Dates and booleans are written as text, not as Excel dates or booleans |
| 2 | `Grouped headers` | `Grouped headers` | Two header rows built from `header_rows`: `Asset` spans two rows, `Speed` and `Fuel` span two columns each, with colours; frozen header |
| 3 | `Compact rows` | `Compact rows` | Seven rows: the detail rows are compact (grouped and hidden) and each bold `Total` row below its details stays visible |
| 4 | `Formulas and links` | `Formulas and links` | Two numbers, a `=SUM(B2:B3)` formula, a website link, a `mailto:` link and a plain text cell |
| 5 | `Locked` | `Locked` | One cell marked locked; any locked cell protects the whole sheet |
| 6 | `Summary` | `Summary` | Claims the name `Summary` |
| 7 | `summary_2` | `summary` | Same name in lower case; renamed with a numeric suffix |
| 8 | `Fleet weeklymonthl` | `Fleet: weekly/monthly overview (2026)` | Long name with forbidden characters; cleaned and shortened |
| 9 | `Custom page` | `Custom page` | Built with each library's native API: a merged bold title over `A1:C1`, bold column titles, two data rows and a `SUM` total |

## What `make compare` checks

`compare` takes the output directory as its only argument. It treats the Python output as the expected side and the Go
output as the actual side, and reads the existing parity helpers under `go/reports/testdata/parity/` without modifying
them. Run it with `make -C interop compare`, or directly, from `python/`:

```bash
cd python && uv run python -I ../interop/compare/main.py ../interop/out
```

or from the repository root:

```bash
uv run --project python python -I interop/compare/main.py interop/out
```

Checks, in order:

1. All six files exist.
2. Encryption state: the two plain files are not encrypted, the two protected files are.
3. Plain XLSX, Go against Python: cell values, styles, merges, column widths and the other attributes the parity dump
   records.
4. Protected XLSX, Go against Python: each file is decrypted with the password first, then compared as in check 3.
5. Decrypted protected workbook equals the plain workbook, for Go and for Python separately, with no exemptions.
6. JSON export, Go against Python: numbers compare as floats, key order does not matter.

A missing or unloadable file (including a wrong password) fails every check that needs it, with a message naming the
file, not only check 1. With a wrong `LAYRZ_INTEROP_PASSWORD`, checks 4 and 5 both fail (both need the decrypted
workbooks), and `make` reports its own non-zero status wrapping the tool's exit status 1.

The comparison is strict: no difference is exempted, and that includes the column widths of the sheet `Custom page`,
which are expected to be identical in both files.

Each check prints one `PASS` or `FAIL` line. Differences of a failing check are printed as paths such as
`sheets.<name>.cells.<ref>.<attr>` (at most 20 per check, then a count of the rest), and the last line is
`N checks, M failed`. A passing run prints exactly this:

```
PASS  1. All six files exist
PASS  2. Plain files unencrypted, protected files encrypted
PASS  3. Plain XLSX, Go vs Python
PASS  4. Protected XLSX, Go vs Python (decrypted)
PASS  5. Decrypted protected workbook equals plain workbook, per language
PASS  6. JSON exports, Go vs Python

6 checks, 0 failed
```

| Exit status | Meaning |
|---|---|
| 0 | Every check passed |
| 1 | At least one check failed |
| 2 | Usage error: wrong number of arguments or the directory does not exist |

The tool writes nothing except the decrypted copies, inside a temporary directory that it removes on exit; it never
writes into the repository, and it never prints the password.

**What the comparison cannot see:** cached formula values, the row `collapsed` attribute, sheet-protection option
attributes and encryption parameters are not in the dump, and nothing here opens the files in Microsoft Excel. That is
what the checklist is for.

## Differences that are by design

- The files differ in what they store for formulas (Go stores no cached result, Python stores a cached `0`), in the
  `collapsed` attribute on rows and in the sheet-protection option attributes; the comparison does not look at them.
- If you write your own custom pages in Go: excelize writes an empty colour element for a font or border style created
  without a colour, which can render differently from xlsxwriter's default. Give custom styles an explicit colour; the
  Go custom page in this folder uses the theme text colour to match xlsxwriter.
- The two engines encrypt with different schemes: Go writes ECMA-376 Standard encryption (AES-128, SHA-1) and Python
  writes Agile encryption (AES-256, SHA-512). Each engine's files must open in the other's tooling.

## Linting by hand

The folder is excluded from the SDK checks, so lint it yourself when you change it:

```bash
cd python && uv run ruff check --config pyproject.toml ../interop
cd interop/go && go build -o /dev/null ./... && go vet ./... && gofmt -l .
cd interop/go && golangci-lint run --config ../../go/.golangci.yaml ./...
```

## Excel checklist

> **Nothing in this checklist has been verified in Microsoft Excel yet.** The files have only been checked in
> LibreOffice and with Python readers. Treat every unticked box as unknown, not as passing.

Open the four plain and protected files from `interop/out/`: `go_report.xlsx`, `python_report.xlsx`,
`go_report_protected.xlsx` and `python_report_protected.xlsx`. The protected ones use the password above.
Write `ok`, `fail` or `n/a` in the Go and Python columns.

| Item | Go | Python | Notes |
|---|---|---|---|
| `go_report.xlsx` / `python_report.xlsx` open without a repair prompt | | | |
| `go_report_protected.xlsx` / `python_report_protected.xlsx` ask for a password | | | |
| Both protected files open with the password | | | |
| Observe how Excel handles a wrong or missing password on both protected files (refused with a prompt or an error). Python readers and headless LibreOffice are known to refuse them; Excel is not verified | | | |
| Sheet order is as in the table above, nine sheets | | | |
| Sheet names include `summary_2` and `Fleet weeklymonthl` | | | |
| `Data types`: header row stays frozen while scrolling | | | |
| `Data types`: integer column shows whole numbers; float column shows two decimals (`12.50`, `0.13`, `1000.00`) | | | |
| `Data types`: the Date column shows text like `2026-01-15 08:30:00` and Date custom shows `15/01/2026 08:30` (text cells, not Excel dates) | | | |
| `Data types`: the Active column shows the text `Yes` / `No` | | | |
| `Data types`: the Amount column is formatted as currency with two decimals; the negative amount (`-250.75`) is shown in red and without a minus sign (`$ 250.75`), because the negative section of the number format carries no sign (the Python engine's format; Go matches it) | | | |
| `Data types`: dark cells (`#000000`, `#C00000`, header `#1F4E78`) have white text | | | |
| `Grouped headers`: `Asset` is merged over two rows | | | |
| `Grouped headers`: `Speed` and `Fuel` are each merged over two columns | | | |
| `Grouped headers`: both header rows stay frozen | | | |
| `Compact rows`: the outline gutter with expand/collapse controls is shown | | | |
| `Compact rows`: detail rows start hidden and the `Total` rows stay visible | | | |
| `Compact rows`: expanding shows the detail rows directly above each `Total` | | | |
| `Formulas and links`: the sum formula shows 42. Excel is expected to recalculate on open and show 42 in both files (not verified in Excel). The Go file stores the formula without a cached value and the Python file stores a cached `0`; both set full recalculation on load. A viewer that computes formulas lacking a cached value shows 42 for Go and 0 for Python; a reader of stored values only gets an empty cell for Go and 0 for Python | | | |
| `Formulas and links`: the website cell is a working hyperlink | | | |
| `Formulas and links`: the mail cell is a working hyperlink | | | |
| `Locked`: the sheet is protected and editing the cell `Protected` is refused | | | |
| `Locked`: the cell `Change me` is also refused, because every cell is locked by default and no cell is unlocked | | | |
| `Custom page`: merged bold title over `A1:C1` | | | |
| `Custom page`: bold column titles | | | |
| `Custom page`: columns A, B and C have the same widths in both files (`37.0`, `8.71`, `9.57`) | | | |
| `Custom page`: total shows 6. Excel is expected to recalculate on open and show 6 in both files (not verified in Excel). The Go file stores the formula without a cached value and the Python file stores a cached `0`; both set full recalculation on load. A viewer that computes formulas lacking a cached value shows 6 for Go and 0 for Python; a reader of stored values only gets an empty cell for Go and 0 for Python | | | |

**Differences found:**

&nbsp;

&nbsp;

&nbsp;
