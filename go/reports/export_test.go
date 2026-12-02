package reports

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// exportClock returns a clock fixed at the given instant.
func exportClock(t time.Time) func() time.Time { return func() time.Time { return t } }

// exportDirEntries lists the names in dir.
func exportDirEntries(t testing.TB, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}

	return names
}

func TestExportNamesTheFileWithTheInjectedClock(t *testing.T) {
	dir := t.TempDir()
	now := time.UnixMilli(1_700_000_000_123)
	r := xlsxwSimple("Trips")
	r.Name = "Mi Reporte/ä:*"

	path, res, err := r.Export(dir, ExportOptions{Now: exportClock(now)})
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(dir, "Mi Reporteä_1700000000123.xlsx"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}

	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %+v, want none", res.Warnings)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !xlsxwIsZip(data) {
		t.Error("the exported file is not a plain workbook")
	}

	if got := exportDirEntries(t, dir); len(got) != 1 {
		t.Errorf("directory = %v, want only the report", got)
	}
}

func TestExportDefaultsToTheCurrentTime(t *testing.T) {
	before := time.Now().UnixMilli()

	path, _, err := xlsxwSimple("Trips").Export(t.TempDir(), ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}

	stamp := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "enc_"), ".xlsx")

	var ms int64
	if _, err := fmt.Sscan(stamp, &ms); err != nil || ms < before || ms > time.Now().UnixMilli() {
		t.Errorf("file name %q carries %q, want a timestamp between the call and now", filepath.Base(path), stamp)
	}
}

func TestExportEncrypted(t *testing.T) {
	dir := t.TempDir()

	path, _, err := xlsxwSimple("Trips").Export(dir, ExportOptions{Password: "Passw0rd", Now: exportClock(time.UnixMilli(1))})
	if err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenFile(path, excelize.Options{Password: "Passw0rd"})
	if err != nil {
		t.Fatalf("open the exported file: %v", err)
	}

	defer func() { _ = f.Close() }()

	if got, _ := f.GetCellValue("Trips", "A2"); got != "hello" {
		t.Errorf("A2 = %q, want hello", got)
	}

	if _, err := excelize.OpenFile(path, excelize.Options{Password: "nope"}); !errors.Is(err, excelize.ErrWorkbookPassword) {
		t.Errorf("wrong password: error = %v, want ErrWorkbookPassword", err)
	}

	if got := exportDirEntries(t, dir); len(got) != 1 {
		t.Errorf("directory = %v, want only the report", got)
	}
}

func TestExportLeavesNoFileOnError(t *testing.T) {
	errBuilder := errors.New("builder failed")
	boom := &CustomReportPage{Name: "Boom", Builder: func(*excelize.File, string) error { return errBuilder }}

	tests := []struct {
		name   string
		report Report
		opts   ExportOptions
		want   error
	}{
		{"password too long", xlsxwSimple("Trips"), ExportOptions{Password: strings.Repeat("a", 256)}, ErrPasswordTooLong},
		{"builder error", Report{Name: "r", Pages: []Page{boom}}, ExportOptions{}, errBuilder},
		{"builder error and password", Report{Name: "r", Pages: []Page{boom}}, ExportOptions{Password: "x"}, errBuilder},
		{"missing builder", Report{Name: "r", Pages: []Page{&CustomReportPage{Name: "N"}}}, ExportOptions{}, ErrMissingBuilder},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()

			path, res, err := tc.report.Export(dir, tc.opts)
			if !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want one wrapping %v", err, tc.want)
			}

			if path != "" || len(res.Warnings) != 0 {
				t.Errorf("path = %q, warnings = %+v, want zero values on error", path, res.Warnings)
			}

			if got := exportDirEntries(t, dir); len(got) != 0 {
				t.Errorf("directory = %v, want it empty", got)
			}
		})
	}
}

func TestExportReplacesAnExistingFile(t *testing.T) {
	dir := t.TempDir()
	opts := ExportOptions{Now: exportClock(time.UnixMilli(42))}
	existing := filepath.Join(dir, "enc_42.xlsx")

	if err := os.WriteFile(existing, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	path, res, err := xlsxwSimple("Trips").Export(dir, opts)
	if err != nil || path != existing {
		t.Fatalf("Export = %q, %v, want %q", path, err, existing)
	}

	if len(res.Warnings) != 1 || res.Warnings[0].Page != "" || !strings.Contains(res.Warnings[0].Message, "already exists") {
		t.Errorf("warnings = %+v, want one about the replaced file", res.Warnings)
	}

	if data, _ := os.ReadFile(existing); !xlsxwIsZip(data) {
		t.Error("the old file was not replaced by a workbook")
	}
}

func TestExportFailsWhenTheDirectoryIsMissing(t *testing.T) {
	_, _, err := xlsxwSimple("Trips").Export(filepath.Join(t.TempDir(), "missing"), ExportOptions{})
	if err == nil {
		t.Error("Export into a missing directory must fail")
	}
}
