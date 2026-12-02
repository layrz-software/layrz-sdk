package reports

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// parityOriginalMirror maps each of the 24 ORIGINAL Python tests of python/tests/test_report.py to the Go test that
// mirrors it. The Python file also holds newer tests for sheet names and encryption; the Go side covers those with
// the writer's sheet-name and encryption tests and they need no 1:1 mirror, so they are deliberately not listed.
var parityOriginalMirror = []struct{ python, golang string }{
	{"test_flat_page_is_unchanged", "TestFlatPageIsUnchanged"},
	{"test_flat_header_defaults_to_unit_spans", "TestFlatHeaderDefaultsToUnitSpans"},
	{"test_grid_coordinates", "TestGridCoordinates"},
	{"test_headers_derived_from_header_rows", "TestHeadersDerivedFromHeaderRows"},
	{"test_leaf_colspan_repeats_per_column", "TestLeafColspanRepeatsPerColumn"},
	{"test_is_single_guards_merge_precondition", "TestIsSingleGuardsMergePrecondition"},
	{"test_hole_raises", "TestHoleRaises"},
	{"test_overlap_raises", "TestOverlapRaises"},
	{"test_rowspan_overflow_raises", "TestRowspanOverflowRaises"},
	{"test_headers_and_header_rows_conflict_raises", "TestHeadersAndHeaderRowsConflictRaises"},
	{"test_flat_header_with_span_is_validated_at_construction", "TestFlatHeaderWithSpanIsValidatedAtConstruction"},
	{"test_negative_span_rejected", "TestNegativeSpanRejected"},
	{"test_matrix_merges_shared_group", "TestMatrixMergesSharedGroup"},
	{"test_matrix_keeps_distinct_groups_apart", "TestMatrixKeepsDistinctGroupsApart"},
	{"test_matrix_does_not_merge_differently_styled_labels", "TestMatrixDoesNotMergeDifferentlyStyledLabels"},
	{"test_matrix_pads_short_stack_downward", "TestMatrixPadsShortStackDownward"},
	{"test_matrix_rejects_empty_column", "TestMatrixRejectsEmptyColumn"},
	{"test_matrix_accepts_report_header_instances", "TestMatrixAcceptsReportHeaderInstances"},
	{"test_export_json_flat_is_unchanged", "TestExportJSONFlatIsUnchanged"},
	{"test_export_json_grouped_shape", "TestExportJSONGroupedShape"},
	{"test_export_xlsx_never_merges_a_single_cell", "TestWriteNeverMergesASingleCell"},
	{"test_export_xlsx_without_headers_keeps_blank_first_row", "TestWriteWithoutHeadersKeepsBlankFirstRow"},
	{"test_export_xlsx_merges_and_offsets", "TestWriteMergesAndOffsets"},
	{"test_export_xlsx_flat_matches_legacy_layout", "TestWriteFlatMatchesLegacyLayout"},
}

// parityFamilies are the case families of the parity suite. sheet_names is a family of ten cases, e01 to e10.
var parityFamilies = []string{
	"flat_types", "grouped_headers_freeze", "no_headers", "compact_rows", "locked_cell", "formulas_and_urls",
	"conversions", "zero_pages", "dark_colors", "wide_and_empty", "sheet_names",
}

// parityDir is the directory of the parity fixtures.
var parityDir = filepath.Join("testdata", "parity")

// TestParityMirrorsOriginalPythonTests checks that each of the 24 original Python tests has a Go counterpart test in
// this package. It is skipped when the Python test file is absent, which is the case when the Go module is consumed
// outside the monorepo.
func TestParityMirrorsOriginalPythonTests(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "python", "tests", "test_report.py"))
	if err != nil {
		t.Skipf("python test file not available: %v", err)
	}

	pythonTests := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^(?:async )?def (test_\w+)\(`).FindAllStringSubmatch(string(src), -1) {
		pythonTests[m[1]] = true
	}

	goTests := parityGoTests(t)

	if len(parityOriginalMirror) != 24 {
		t.Fatalf("the audit lists %d original tests, want 24", len(parityOriginalMirror))
	}

	for _, m := range parityOriginalMirror {
		if !pythonTests[m.python] {
			t.Errorf("python test %s is no longer in test_report.py: update the audit", m.python)
		}

		if !goTests[m.golang] {
			t.Errorf("python test %s has no Go counterpart %s", m.python, m.golang)
		}
	}
}

// parityGoTests returns the names of the Test functions declared in the *_test.go files of this package.
func parityGoTests(t testing.TB) map[string]bool {
	t.Helper()

	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]bool{}
	fset := token.NewFileSet()

	for _, file := range files {
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}

		for _, decl := range parsed.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				tests[fn.Name.Name] = true
			}
		}
	}

	return tests
}

// parityCases returns the sorted names of every case that has a definition file.
func parityCases(t testing.TB) []string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(parityDir, "*.definition.json"))
	if err != nil {
		t.Fatal(err)
	}

	cases := make([]string, 0, len(files))
	for _, file := range files {
		cases = append(cases, strings.TrimSuffix(filepath.Base(file), ".definition.json"))
	}

	sort.Strings(cases)

	return cases
}

// TestParityFixturesAreComplete checks that every case has its three files, that all eleven families of the
// parity suite are present, and that the case list the XLSX writer test compares is exactly the committed set.
func TestParityFixturesAreComplete(t *testing.T) {
	cases := parityCases(t)
	if len(cases) == 0 {
		t.Fatal("no parity fixtures found")
	}

	present := map[string]bool{}

	for _, name := range cases {
		present[name] = true

		for _, suffix := range []string{".expected.json", ".xlsxdump.json"} {
			if _, err := os.Stat(filepath.Join(parityDir, name+suffix)); err != nil {
				t.Errorf("case %s: %v", name, err)
			}
		}
	}

	for _, family := range parityFamilies {
		if family == "sheet_names" {
			for i := 1; i <= 10; i++ {
				if name := "sheet_names_e" + parityTwoDigits(i); !present[name] {
					t.Errorf("sheet-name case %s is missing", name)
				}
			}

			continue
		}

		if !present[family] {
			t.Errorf("case family %s is missing", family)
		}
	}

	if len(cases) != 20 {
		t.Errorf("%d cases, want 20 (10 families plus E1 to E10)", len(cases))
	}

	want := append([]string(nil), xlsxwFixtureCases...)
	sort.Strings(want)

	if strings.Join(cases, ",") != strings.Join(want, ",") {
		t.Errorf("committed cases %v differ from the cases the writer test compares %v", cases, want)
	}
}

// parityTwoDigits formats n with at least two digits.
func parityTwoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}

	return strconv.Itoa(n)
}

// parityEndToEnd are the cases the end-to-end test exports: a flat page, merged headers with a frozen pane, compact
// rows, a duplicate-name case and a report without pages.
var parityEndToEnd = []string{
	"flat_types", "grouped_headers_freeze", "compact_rows", "dark_colors", "sheet_names_e03", "zero_pages",
}

// parityPassword is the password the end-to-end test encrypts with. It is deliberately non-ASCII.
const parityPassword = "Layrz-Test-2026-ñ"

// TestParityEndToEnd drives only the public API: Report.Export to a directory, with and without a password, reopens
// the file with excelize and compares sheet names and cell values with the fixture dump, and compares the JSON export
// of the same report with the expected JSON.
func TestParityEndToEnd(t *testing.T) {
	for _, name := range parityEndToEnd {
		t.Run(name, func(t *testing.T) {
			report := jsonLoadDefinition(t, filepath.Join(parityDir, name+".definition.json"))
			want := parityLoadDump(t, name)

			for _, password := range []string{"", parityPassword} {
				label := "plain"
				if password != "" {
					label = "encrypted"
				}

				t.Run(label, func(t *testing.T) {
					path, _, err := report.Export(t.TempDir(), ExportOptions{
						Password: password,
						Now:      func() time.Time { return time.UnixMilli(1_700_000_000_123) },
					})
					if err != nil {
						t.Fatalf("Export: %v", err)
					}

					if filepath.Base(path) != report.Filename(time.UnixMilli(1_700_000_000_123)) {
						t.Errorf("file name %q is not the report file name", filepath.Base(path))
					}

					parityCompareFile(t, path, password, want)
				})
			}

			parityCompareJSON(t, name, report)
		})
	}
}

// parityLoadDump reads the XLSX dump of a case.
func parityLoadDump(t testing.TB, name string) xlsxwDump {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(parityDir, name+".xlsxdump.json"))
	if err != nil {
		t.Fatal(err)
	}

	var dump xlsxwDump
	if err := json.Unmarshal(raw, &dump); err != nil {
		t.Fatalf("%s dump: %v", name, err)
	}

	return dump
}

// parityCompareFile reopens an exported file, with the password when there is one, and compares it with the dump.
// Without a password the whole semantic dump is compared; with one, sheet names and the values of the text and number
// cells are.
func parityCompareFile(t *testing.T, path, password string, want xlsxwDump) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if password == "" {
		if !xlsxwIsZip(data) {
			t.Fatal("an unencrypted export must be a zip")
		}

		xlsxwCompare(t, filepath.Base(path), xlsxwDumpWorkbook(t, data), want)

		return
	}

	if xlsxwIsZip(data) || !xlsxwIsOLE(data) {
		t.Fatal("an encrypted export must be an OLE container")
	}

	if _, err := excelize.OpenFile(path); err == nil {
		t.Fatal("opening an encrypted export without the password must fail")
	}

	f, err := excelize.OpenFile(path, excelize.Options{Password: password})
	if err != nil {
		t.Fatalf("open with the password: %v", err)
	}

	defer func() { _ = f.Close() }()

	parityCompareValues(t, f, want)
}

// parityCompareValues compares the sheet names of f and the value of every string and number cell with the dump.
func parityCompareValues(t *testing.T, f *excelize.File, want xlsxwDump) {
	t.Helper()

	names := f.GetSheetList()
	if len(names) != len(want.Sheets) {
		t.Fatalf("sheets %v, want %d of them", names, len(want.Sheets))
	}

	for i, sheet := range want.Sheets {
		if names[i] != sheet.Name {
			t.Errorf("sheet %d is %q, want %q", i, names[i], sheet.Name)
		}

		for axis, cell := range sheet.Cells {
			if cell.Type != "string" && cell.Type != "number" {
				continue
			}

			got, err := f.GetCellValue(sheet.Name, axis, excelize.Options{RawCellValue: true})
			if err != nil {
				t.Errorf("%s!%s: %v", sheet.Name, axis, err)

				continue
			}

			if !parityValueEqual(cell, got) {
				t.Errorf("%s!%s = %q, want %v", sheet.Name, axis, got, cell.Value)
			}
		}
	}
}

// parityValueEqual reports whether the raw text of a cell agrees with the dumped value: strings exactly, numbers as
// float64.
func parityValueEqual(cell xlsxwCell, got string) bool {
	switch want := cell.Value.(type) {
	case string:
		return got == want
	case float64:
		n, err := strconv.ParseFloat(got, 64)

		return err == nil && (n == want || math.Abs(n-want) <= math.Abs(want)*1e-12)
	default:
		return false
	}
}

// parityCompareJSON checks that the JSON export of the report equals the expected JSON of the case, semantically.
func parityCompareJSON(t *testing.T, name string, report Report) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(parityDir, name+".expected.json"))
	if err != nil {
		t.Fatal(err)
	}

	var want any

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	if err := dec.Decode(&want); err != nil {
		t.Fatal(err)
	}

	got, err := report.ExportJSON("")
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}

	var gotAny any

	dec = json.NewDecoder(bytes.NewReader(encoded))
	dec.UseNumber()

	if err := dec.Decode(&gotAny); err != nil {
		t.Fatal(err)
	}

	if !parityJSONEqual(gotAny, want) {
		t.Errorf("JSON export of %s differs from the expected JSON:\n got  %s\n want %s", name, encoded, raw)
	}
}

// parityJSONEqual compares two decoded JSON values, treating numbers by value.
func parityJSONEqual(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}

		for k, v := range x {
			if w, ok := y[k]; !ok || !parityJSONEqual(v, w) {
				return false
			}
		}

		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}

		for i := range x {
			if !parityJSONEqual(x[i], y[i]) {
				return false
			}
		}

		return true
	case json.Number:
		y, ok := b.(json.Number)
		if !ok {
			return false
		}

		fx, ex := x.Float64()
		fy, ey := y.Float64()

		return ex == nil && ey == nil && fx == fy
	default:
		return a == b
	}
}
