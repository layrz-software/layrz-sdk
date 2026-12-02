package reports

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// xlsxwMatrix is the grouped header of the Python tests: one column, then two columns under a shared group.
var xlsxwMatrix = [][]any{{"Asset"}, {"Speed", "Max"}, {"Speed", "Avg"}}

// xlsxwRowOf returns a row of text cells.
func xlsxwRowOf(values ...string) ReportRow {
	row := ReportRow{}
	for _, v := range values {
		row.Content = append(row.Content, NewReportCol(v))
	}

	return row
}

// xlsxwGrouped returns the grouped page of the Python tests.
func xlsxwGrouped(t testing.TB, freeze bool) *ReportPage {
	t.Helper()

	p, err := NewReportPageFromHeaderMatrix("Trips", xlsxwMatrix, []ReportRow{xlsxwRowOf("a", "b", "c")}, freeze)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// xlsxwFlat returns a flat page with the given headers and rows.
func xlsxwFlat(name string, freeze bool, headers []string, rows ...ReportRow) *ReportPage {
	p := &ReportPage{Name: name, Rows: rows, FreezeHeader: freeze}
	for _, h := range headers {
		p.Headers = append(p.Headers, NewReportHeader(h))
	}

	return p
}

// xlsxwWrite writes the report and returns the workbook bytes and the result.
func xlsxwWrite(t testing.TB, r Report, opts ExportOptions) ([]byte, Result) {
	t.Helper()

	var buf bytes.Buffer

	res, err := r.Write(&buf, opts)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	return buf.Bytes(), res
}

// xlsxwSimple returns a report whose pages hold a header "H" and a cell "hello".
func xlsxwSimple(names ...string) Report {
	r := Report{Name: "enc"}
	for _, n := range names {
		r.Pages = append(r.Pages, xlsxwFlat(n, false, []string{"H"}, xlsxwRowOf("hello")))
	}

	return r
}

// xlsxwCell reads the text of one cell of the first sheet.
func xlsxwCellText(t testing.TB, f *excelize.File, axis string) string {
	t.Helper()

	v, err := f.GetCellValue(f.GetSheetName(0), axis)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestWriteNeverMergesASingleCell(t *testing.T) {
	r := Report{Name: "r", Pages: []Page{xlsxwGrouped(t, false), xlsxwFlat("Flat", false, []string{"A"})}}

	data, res := xlsxwWrite(t, r, ExportOptions{})
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %+v, want none", res.Warnings)
	}

	f := xlsxwOpen(t, data)
	for _, sheet := range f.GetSheetList() {
		merges, err := f.GetMergeCells(sheet, true)
		if err != nil {
			t.Fatal(err)
		}

		for _, m := range merges {
			if m.GetStartAxis() == m.GetEndAxis() {
				t.Errorf("sheet %q merges the single cell %s", sheet, m.GetStartAxis())
			}
		}
	}
}

func TestWriteWithoutHeadersKeepsBlankFirstRow(t *testing.T) {
	page := &ReportPage{Name: "Bare", Rows: []ReportRow{xlsxwRowOf("a")}}
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})
	f := xlsxwOpen(t, data)

	if got := xlsxwCellText(t, f, "A1"); got != "" {
		t.Errorf("A1 = %q, want empty", got)
	}

	if got := xlsxwCellText(t, f, "A2"); got != "a" {
		t.Errorf("A2 = %q, want a", got)
	}
}

func TestWriteMergesAndOffsets(t *testing.T) {
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{xlsxwGrouped(t, true)}}, ExportOptions{})
	f := xlsxwOpen(t, data)
	sheet := f.GetSheetName(0)

	merges, err := f.GetMergeCells(sheet, true)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}
	for _, m := range merges {
		got[m.GetStartAxis()+":"+m.GetEndAxis()] = true
	}

	if want := map[string]bool{"A1:A2": true, "B1:C1": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("merges = %v, want %v", got, want)
	}

	for axis, want := range map[string]string{"A1": "Asset", "B1": "Speed", "B2": "Max", "C2": "Avg", "A3": "a"} {
		if v := xlsxwCellText(t, f, axis); v != want {
			t.Errorf("%s = %q, want %q", axis, v, want)
		}
	}

	panes, err := f.GetPanes(sheet)
	if err != nil {
		t.Fatal(err)
	}

	if !panes.Freeze || panes.TopLeftCell != "A3" || panes.YSplit != 2 {
		t.Errorf("panes = %+v, want frozen at A3", panes)
	}
}

func TestWriteFlatMatchesLegacyLayout(t *testing.T) {
	page := xlsxwFlat("Flat", true, []string{"A", "B"}, xlsxwRowOf("a", "b"))
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})
	f := xlsxwOpen(t, data)

	if merges, _ := f.GetMergeCells(f.GetSheetName(0), true); len(merges) != 0 {
		t.Errorf("merges = %v, want none", merges)
	}

	for axis, want := range map[string]string{"A1": "A", "B1": "B", "A2": "a", "B2": "b"} {
		if v := xlsxwCellText(t, f, axis); v != want {
			t.Errorf("%s = %q, want %q", axis, v, want)
		}
	}

	panes, _ := f.GetPanes(f.GetSheetName(0))
	if !panes.Freeze || panes.TopLeftCell != "A2" {
		t.Errorf("panes = %+v, want frozen at A2", panes)
	}
}

func TestWriteWithoutPagesKeepsDefaultSheet(t *testing.T) {
	data, res := xlsxwWrite(t, Report{Name: "empty"}, ExportOptions{})

	if got := xlsxwOpen(t, data).GetSheetList(); !reflect.DeepEqual(got, []string{"Sheet1"}) {
		t.Errorf("sheets = %v, want [Sheet1]", got)
	}

	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %+v, want none", res.Warnings)
	}
}

// xlsxwCountingWriter counts the Write calls it receives.
type xlsxwCountingWriter struct {
	calls int
	buf   bytes.Buffer
}

func (c *xlsxwCountingWriter) Write(p []byte) (int, error) {
	c.calls++

	return c.buf.Write(p)
}

func TestWriteWritesOnce(t *testing.T) {
	var w xlsxwCountingWriter

	if _, err := xlsxwSimple("Trips").Write(&w, ExportOptions{}); err != nil {
		t.Fatal(err)
	}

	if w.calls != 1 {
		t.Errorf("Write calls = %d, want 1", w.calls)
	}
}

// xlsxwFailingWriter fails every write.
type xlsxwFailingWriter struct{}

var errXlsxwDisk = errors.New("disk full")

func (xlsxwFailingWriter) Write([]byte) (int, error) { return 0, errXlsxwDisk }

func TestWriteReportsWriterError(t *testing.T) {
	_, err := xlsxwSimple("Trips").Write(xlsxwFailingWriter{}, ExportOptions{})
	if !errors.Is(err, errXlsxwDisk) {
		t.Errorf("error = %v, want the writer error", err)
	}
}

func TestWriteDoesNotMutateTheReport(t *testing.T) {
	page := &ReportPage{
		Name:       "Grouped",
		HeaderRows: [][]ReportHeader{{NewReportHeader("A"), NewReportHeader("B")}},
		Rows:       []ReportRow{xlsxwRowOf("a", "b")},
	}
	r := Report{Name: "r", Pages: []Page{page}}

	xlsxwWrite(t, r, ExportOptions{})

	if len(page.Headers) != 0 {
		t.Errorf("Headers = %v, want the page untouched", page.Headers)
	}

	if err := page.Validate(); err != nil || len(page.Headers) != 2 {
		t.Errorf("a later Validate must still derive the headers, got %v and %v", page.Headers, err)
	}
}

func TestWriteSetsTheUsedRange(t *testing.T) {
	page := xlsxwFlat("P", false, []string{"A", "B", "C"}, xlsxwRowOf("1", "2", "3"), xlsxwRowOf("4", "5", "6"))
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	if got, _ := xlsxwOpen(t, data).GetSheetDimension("P"); got != "A1:C3" {
		t.Errorf("dimension = %q, want A1:C3", got)
	}

	bare := &ReportPage{Name: "Bare", Rows: []ReportRow{xlsxwRowOf("a")}}
	data, _ = xlsxwWrite(t, Report{Name: "r", Pages: []Page{bare}}, ExportOptions{})

	if got, _ := xlsxwOpen(t, data).GetSheetDimension("Bare"); got != "A2" {
		t.Errorf("dimension = %q, want A2", got)
	}
}

func TestWriteClampsTooWideColumns(t *testing.T) {
	page := xlsxwFlat("Wide", false, []string{strings.Repeat("X", 300)}, xlsxwRowOf("a"))
	data, res := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	width, err := xlsxwOpen(t, data).GetColWidth("Wide", "A")
	if err != nil || width != 255 {
		t.Errorf("width = %v (%v), want 255", width, err)
	}

	if len(res.Warnings) != 1 {
		t.Fatalf("warnings = %+v, want one", res.Warnings)
	}

	w := res.Warnings[0]
	if w.Page != "Wide" || w.Row != 0 || w.Col != 1 || !strings.Contains(w.Message, "clamped") {
		t.Errorf("warning = %+v, want a column-1 clamp warning on page Wide", w)
	}
}

func TestWriteReturnsCellWarnings(t *testing.T) {
	bad := NewReportCol("abc")
	bad.DataType = DataTypeInt
	page := xlsxwFlat("W", false, []string{"A", "B"}, ReportRow{Content: []ReportCol{NewReportCol("x"), bad}})
	page.Rows = append(page.Rows, xlsxwRowOf("only one"))

	data, res := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	// The widest row has as many cells as there are headers, so only the cell warning applies.
	want := []Warning{{Page: "W", Row: 2, Col: 2, Message: "Invalid int value: abc"}}
	if !reflect.DeepEqual(res.Warnings, want) {
		t.Errorf("warnings = %+v, want %+v", res.Warnings, want)
	}

	if got := xlsxwCellText(t, xlsxwOpen(t, data), "B2"); got != "abc" {
		t.Errorf("B2 = %q, want the raw content", got)
	}

	page.Headers = append(page.Headers, NewReportHeader("C"))
	_, res = xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	if len(res.Warnings) == 0 || res.Warnings[0].Message != "headers declare 3 column(s) but the widest row has 2 cell(s)" {
		t.Errorf("warnings = %+v, want the column count mismatch first", res.Warnings)
	}
}

func TestWriteProtectsTheSheetWhenACellIsLocked(t *testing.T) {
	locked := NewReportCol("l")
	locked.Lock = true
	page := xlsxwFlat("P", false, []string{"A"}, ReportRow{Content: []ReportCol{locked}}, xlsxwRowOf("free"))
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page, xlsxwFlat("Q", false, []string{"A"})}}, ExportOptions{})

	if dump := xlsxwDumpWorkbook(t, data); !dump.Sheets[0].Protected || dump.Sheets[1].Protected {
		t.Errorf("protected = %v/%v, want true/false", dump.Sheets[0].Protected, dump.Sheets[1].Protected)
	}
}

func TestWriteGroupsAndHidesCompactRows(t *testing.T) {
	compact := xlsxwRowOf("c")
	compact.Compact = true
	page := xlsxwFlat("P", false, []string{"A"}, compact, compact, xlsxwRowOf("summary"))
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	want := map[string]xlsxwRow{"2": {Hidden: true, OutlineLevel: 1}, "3": {Hidden: true, OutlineLevel: 1}}
	if got := xlsxwDumpWorkbook(t, data).Sheets[0].Rows; !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}

func TestWriteRejectsWhatItCannotRender(t *testing.T) {
	badColor := xlsxwFlat("P", false, []string{"A"})
	badColor.Headers[0].Color = "red"

	alpha := xlsxwFlat("P", false, []string{"A"})
	alpha.Headers[0].Color = "#11223344"

	badLayout := &ReportPage{Name: "Layout", HeaderRows: [][]ReportHeader{{
		{Content: "A", Rowspan: 3},
	}}}

	badCell := xlsxwFlat("Cell", false, []string{"A"}, ReportRow{Content: []ReportCol{NewReportCol(struct{}{})}})
	badCell.Rows[0].Content[0].DataType = DataTypeDatetime

	tests := []struct {
		name string
		page Page
		want error
	}{
		{"invalid colour", badColor, xlsxcompat.ErrInvalidColor},
		{"colour with an alpha pair", alpha, xlsxcompat.ErrInvalidColor},
		{"invalid layout", badLayout, ErrHeaderLayout},
		{"cell that cannot convert", badCell, ErrCellConversion},
		{"nil page", (*ReportPage)(nil), errNilPage},
		{"nil interface", nil, errNilPage},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer

			_, err := Report{Name: "r", Pages: []Page{tc.page}}.Write(&buf, ExportOptions{})
			if !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want one wrapping %v", err, tc.want)
			}

			if buf.Len() != 0 {
				t.Errorf("wrote %d bytes on error", buf.Len())
			}
		})
	}
}

func TestWriteMergedHeaderWithAnIgnoredLinkStillStylesItsCells(t *testing.T) {
	// A link over xlsxwriter's limit is not written, and neither is the style of the cell that would hold it.
	long := "http://example.com/" + strings.Repeat("a", 2100)
	page := &ReportPage{Name: "P", HeaderRows: [][]ReportHeader{{
		{Content: long, Colspan: 2, Rowspan: 2},
	}}}
	page.HeaderRows = append(page.HeaderRows, nil)

	data, res := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	// The ignored link still counts for the width, so the clamp warnings follow the link warning.
	if len(res.Warnings) == 0 || res.Warnings[0].Row != 1 || res.Warnings[0].Col != 1 {
		t.Fatalf("warnings = %+v, want the first on A1", res.Warnings)
	}

	cells := xlsxwDumpWorkbook(t, data).Sheets[0].Cells
	if _, ok := cells["A1"]; ok {
		t.Error("A1 must stay untouched")
	}

	for _, axis := range []string{"B1", "A2", "B2"} {
		if cells[axis].Style.Border != "thin" {
			t.Errorf("%s is not styled: %+v", axis, cells[axis])
		}
	}
}

func TestXlsxBounds(t *testing.T) {
	var b xlsxBounds

	if ref, ok := b.ref(); ok {
		t.Errorf("empty bounds gave %q", ref)
	}

	b.add(3, 2)

	if ref, _ := b.ref(); ref != "B3" {
		t.Errorf("one cell gave %q, want B3", ref)
	}

	b.add(1, 4)
	b.add(5, 1)

	if ref, _ := b.ref(); ref != "A1:D5" {
		t.Errorf("range = %q, want A1:D5", ref)
	}
}
