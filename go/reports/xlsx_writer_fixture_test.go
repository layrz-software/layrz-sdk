package reports

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// xlsxwFixtureCases are the parity cases the writer is compared against.
var xlsxwFixtureCases = []string{
	"flat_types", "grouped_headers_freeze", "no_headers", "compact_rows", "locked_cell", "dark_colors",
	"wide_and_empty", "zero_pages", "formulas_and_urls", "conversions",
	"sheet_names_e01", "sheet_names_e02", "sheet_names_e03", "sheet_names_e04", "sheet_names_e05",
	"sheet_names_e06", "sheet_names_e07", "sheet_names_e08", "sheet_names_e09", "sheet_names_e10",
}

// xlsxwClamped lists the columns whose fixture width is above Excel's maximum, a whitelisted deviation: Python writes
// the width unchanged and Go clamps it to 255.
var xlsxwClamped = map[string]map[string]bool{
	"wide_and_empty":    {"Wide!A": true},
	"formulas_and_urls": {"Tokens!A": true},
}

// TestWriteMatchesParityFixtures writes every fixture definition and compares the workbook, read back, with the dump
// the Python exporter produced for it.
func TestWriteMatchesParityFixtures(t *testing.T) {
	for _, name := range xlsxwFixtureCases {
		t.Run(name, func(t *testing.T) {
			report := jsonLoadDefinition(t, filepath.Join("testdata", "parity", name+".definition.json"))

			var buf bytes.Buffer
			if _, err := report.Write(&buf, ExportOptions{}); err != nil {
				t.Fatalf("Write: %v", err)
			}

			raw, err := os.ReadFile(filepath.Join("testdata", "parity", name+".xlsxdump.json"))
			if err != nil {
				t.Fatal(err)
			}

			var want xlsxwDump
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}

			xlsxwKeepForCrossRead(t, name, buf.Bytes())
			xlsxwCompare(t, name, xlsxwDumpWorkbook(t, buf.Bytes()), want)
		})
	}
}

// xlsxwKeepForCrossRead writes the workbook of a case to <dir>/<case>.xlsx when LAYRZ_PARITY_XLSX_DIR is set, so a
// second, independent reader (openpyxl, through generate_fixtures.py --check-xlsx-dir) can check it. It does nothing
// when the variable is unset.
func xlsxwKeepForCrossRead(t *testing.T, name string, data []byte) {
	t.Helper()

	dir := os.Getenv("LAYRZ_PARITY_XLSX_DIR")
	if dir == "" {
		return
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("create %s: %v", dir, err)
	}

	if err := os.WriteFile(filepath.Join(dir, name+".xlsx"), data, 0o600); err != nil {
		t.Fatalf("write cross-read workbook: %v", err)
	}
}

// xlsxwCompare reports every difference between the dump read from our workbook and the expected one.
func xlsxwCompare(t *testing.T, name string, got, want xlsxwDump) {
	t.Helper()

	if len(got.Sheets) != len(want.Sheets) {
		t.Fatalf("got %d sheets, want %d", len(got.Sheets), len(want.Sheets))
	}

	for i, w := range want.Sheets {
		g := got.Sheets[i]

		if g.Name != w.Name {
			t.Errorf("sheet %d: name %q, want %q", i, g.Name, w.Name)
		}

		if g.FreezeRows != w.FreezeRows || g.Protected != w.Protected {
			t.Errorf("sheet %q: freeze/protected %d/%v, want %d/%v", w.Name, g.FreezeRows, g.Protected, w.FreezeRows, w.Protected)
		}

		if !reflect.DeepEqual(g.Merges, w.Merges) {
			t.Errorf("sheet %q: merges %v, want %v", w.Name, g.Merges, w.Merges)
		}

		if !reflect.DeepEqual(g.Rows, w.Rows) {
			t.Errorf("sheet %q: rows %v, want %v", w.Name, g.Rows, w.Rows)
		}

		xlsxwCompareColumns(t, name, w.Name, g.Columns, w.Columns)
		xlsxwCompareCells(t, w.Name, g.Cells, w.Cells)
	}
}

// xlsxwCompareColumns compares the widths, expecting 255 where the fixture is a whitelisted clamp.
func xlsxwCompareColumns(t *testing.T, name, sheet string, got, want map[string]float64) {
	t.Helper()

	expect := map[string]float64{}

	for col, width := range want {
		if xlsxwClamped[name][sheet+"!"+col] {
			if width <= 255 {
				t.Errorf("sheet %q column %s is whitelisted as clamped but the fixture width is %v", sheet, col, width)
			}

			width = 255
		}

		expect[col] = width
	}

	if !reflect.DeepEqual(got, expect) {
		t.Errorf("sheet %q: columns %v, want %v", sheet, got, expect)
	}
}

// xlsxwCompareCells compares two sets of dumped cells.
func xlsxwCompareCells(t *testing.T, sheet string, got, want map[string]xlsxwCell) {
	t.Helper()

	for axis, w := range want {
		g, ok := got[axis]
		if !ok {
			t.Errorf("%s!%s: missing, want %+v", sheet, axis, w)

			continue
		}

		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s!%s:\n got  %+v\n want %+v", sheet, axis, g, w)
		}
	}

	for axis, g := range got {
		if _, ok := want[axis]; !ok {
			t.Errorf("%s!%s: unexpected cell %+v", sheet, axis, g)
		}
	}
}
