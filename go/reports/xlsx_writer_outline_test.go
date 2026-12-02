package reports

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"
)

// xlsxwSheetXML returns the XML of the n-th (1-based) worksheet part.
func xlsxwSheetXML(t testing.TB, data []byte, n int) string {
	t.Helper()

	return string(xlsxwPart(t, data, "xl/worksheets/sheet"+strconv.Itoa(n)+".xml"))
}

// xlsxwRowAttrs maps every row number of the sheet XML to the outline attributes of its tag.
func xlsxwRowAttrs(xmlText string) map[int]string {
	re := regexp.MustCompile(`<row r="(\d+)"([^>]*)>`)
	out := map[int]string{}

	for _, m := range re.FindAllStringSubmatch(xmlText, -1) {
		n, _ := strconv.Atoi(m[1])
		attrs := ""

		for _, a := range []string{"hidden", "outlineLevel", "collapsed"} {
			if am := regexp.MustCompile(` ` + a + `="([^"]*)"`).FindStringSubmatch(m[2]); am != nil {
				attrs += " " + a + "=" + am[1]
			}
		}

		out[n] = attrs
	}

	return out
}

// xlsxwCompactPage returns a page whose rows are compact (true) or not (false), in order.
func xlsxwCompactPage(name string, flags ...bool) *ReportPage {
	p := xlsxwFlat(name, false, []string{"A"})

	for _, c := range flags {
		row := xlsxwRowOf("x")
		row.Compact = c
		p.Rows = append(p.Rows, row)
	}

	return p
}

func TestWriteOutlineMatchesThePythonReference(t *testing.T) {
	report := jsonLoadDefinition(t, filepath.Join("testdata", "parity", "compact_rows.definition.json"))
	data, _ := xlsxwWrite(t, report, ExportOptions{})
	xmlText := xlsxwSheetXML(t, data, 1)

	// Taken from compact_rows_python.xlsx, the workbook the Python exporter writes for this case.
	want := map[int]string{
		1: "",
		2: " hidden=1 outlineLevel=1",
		3: " collapsed=1",
		4: " hidden=1 outlineLevel=1",
		5: " hidden=1 outlineLevel=1",
		6: " collapsed=1",
		7: " hidden=1 outlineLevel=1",
	}

	got := xlsxwRowAttrs(xmlText)
	for row, attrs := range want {
		// excelize writes hidden="true"; Excel reads both spellings.
		g := regexp.MustCompile(`hidden=true`).ReplaceAllString(got[row], "hidden=1")
		if g != attrs {
			t.Errorf("row %d attrs = %q, want %q", row, g, attrs)
		}
	}

	if !regexp.MustCompile(`<sheetFormatPr[^>]* outlineLevelRow="1"`).MatchString(xmlText) {
		t.Error("sheetFormatPr lacks outlineLevelRow=\"1\"")
	}
}

func TestWriteOutlineWithoutCompactRowsIsUntouched(t *testing.T) {
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{xlsxwCompactPage("P", false, false)}}, ExportOptions{})
	xmlText := xlsxwSheetXML(t, data, 1)

	if regexp.MustCompile(`collapsed|outlineLevelRow`).MatchString(xmlText) {
		t.Errorf("a page without compact rows got outline attributes: %s", xmlText)
	}

	if got, err := patchOutline(data, nil); err != nil || !bytes.Equal(got, data) {
		t.Errorf("patchOutline without plans changed the workbook (err %v)", err)
	}
}

func TestWriteOutlineEndsWithAGroupAndEmptyRows(t *testing.T) {
	page := xlsxwCompactPage("P", true, false)
	page.Rows = append(page.Rows, ReportRow{}) // an empty row that excelize would not write by itself
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	got := xlsxwRowAttrs(xlsxwSheetXML(t, data, 1))
	if got[3] != " collapsed=1" || got[4] != " collapsed=1" {
		t.Errorf("rows 3 and 4 = %q and %q, want collapsed on both", got[3], got[4])
	}
}

func TestPatchOutlineIsIdempotentAndKeepsOtherParts(t *testing.T) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if _, err := f.NewSheet("Second"); err != nil {
		t.Fatal(err)
	}

	for _, s := range []string{"Sheet1", "Second"} {
		_ = f.SetCellStr(s, "A1", "h")
		_ = f.SetCellStr(s, "A2", "x")
		_ = f.SetCellStr(s, "A3", "y")
		_ = f.SetRowOutlineLevel(s, 2, 1)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}

	plans := map[int]xlsxOutline{1: {collapsed: []int{3}}}

	once, err := patchOutline(buf.Bytes(), plans)
	if err != nil {
		t.Fatal(err)
	}

	twice, err := patchOutline(once, plans)
	if err != nil || !bytes.Equal(once, twice) {
		t.Errorf("a second patch changed the workbook (err %v)", err)
	}

	xlsxwSameEntries(t, buf.Bytes(), once, "xl/worksheets/sheet2.xml")

	if xmlText := xlsxwSheetXML(t, once, 2); !regexp.MustCompile(`outlineLevelRow="1"`).MatchString(xmlText) ||
		xlsxwRowAttrs(xmlText)[3] != " collapsed=1" {
		t.Errorf("sheet 2 was not patched: %s", xmlText)
	}

	if _, err := excelize.OpenReader(bytes.NewReader(once)); err != nil {
		t.Errorf("the patched workbook does not open: %v", err)
	}
}

// xlsxwSameEntries checks that two workbooks have the same entries in the same order with the same method, and the
// same content except for the entry named changed, which must differ.
func xlsxwSameEntries(t *testing.T, before, after []byte, changed string) {
	t.Helper()

	zb, _ := zip.NewReader(bytes.NewReader(before), int64(len(before)))
	za, err := zip.NewReader(bytes.NewReader(after), int64(len(after)))
	if err != nil {
		t.Fatal(err)
	}

	if len(zb.File) != len(za.File) {
		t.Fatalf("entries: %d before, %d after", len(zb.File), len(za.File))
	}

	read := func(f *zip.File) []byte {
		rc, _ := f.Open()
		defer func() { _ = rc.Close() }()
		b, _ := io.ReadAll(rc)

		return b
	}

	for i := range zb.File {
		b, a := zb.File[i], za.File[i]
		if b.Name != a.Name || b.Method != a.Method {
			t.Errorf("entry %d: %s/%d became %s/%d", i, b.Name, b.Method, a.Name, a.Method)
		}

		if same := bytes.Equal(read(b), read(a)); same == (b.Name == changed) {
			t.Errorf("entry %s: unchanged = %v, want %v", b.Name, same, b.Name != changed)
		}
	}
}

func TestWriteOutlinePatchesOnlyTheCompactPages(t *testing.T) {
	custom := &CustomReportPage{Name: "Custom", Builder: xlsxwFill}
	r := Report{Name: "r", Pages: []Page{
		xlsxwCompactPage("One", true, false), custom, xlsxwCompactPage("Flat", false, false),
		xlsxwCompactPage("Four", false, true, false),
	}}

	data, _ := xlsxwWrite(t, r, ExportOptions{})

	for n, wantPatched := range map[int]bool{1: true, 2: false, 3: false, 4: true} {
		got := regexp.MustCompile(`outlineLevelRow="1"`).MatchString(xlsxwSheetXML(t, data, n))
		if got != wantPatched {
			t.Errorf("sheet %d patched = %v, want %v", n, got, wantPatched)
		}
	}

	if got := xlsxwRowAttrs(xlsxwSheetXML(t, data, 4)); got[2] != " collapsed=1" || got[4] != " collapsed=1" {
		t.Errorf("sheet 4 rows = %v, want collapsed on the non-compact data rows", got)
	}
}

func TestWriteOutlineSurvivesEncryption(t *testing.T) {
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{xlsxwCompactPage("P", true, false)}},
		ExportOptions{Password: "Passw0rd"})

	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{Password: "Passw0rd"})
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = f.Close() }()

	if v, _ := f.GetRowOutlineLevel("P", 2); v != 1 {
		t.Errorf("outline level of row 2 = %d, want 1", v)
	}
}

func TestXlsxPatchSheetInsertsMissingRowsInOrder(t *testing.T) {
	src := `<worksheet><sheetData><row r="2"><c r="A2"/></row><row r="6"><c r="A6"/></row></sheetData></worksheet>`

	out, err := xlsxPatchSheet([]byte(src), xlsxOutline{collapsed: []int{1, 4, 6, 9}})
	if err != nil {
		t.Fatal(err)
	}

	want := `<worksheet><sheetFormatPr defaultRowHeight="15" outlineLevelRow="1"/><sheetData>` +
		`<row r="1" collapsed="1"></row><row r="2"><c r="A2"/></row><row r="4" collapsed="1"></row>` +
		`<row r="6" collapsed="1"><c r="A6"/></row><row r="9" collapsed="1"></row></sheetData></worksheet>`
	if string(out) != want {
		t.Errorf("patched =\n%s\nwant\n%s", out, want)
	}

	empty, err := xlsxPatchSheet([]byte(`<worksheet><sheetData/></worksheet>`), xlsxOutline{collapsed: []int{2}})
	if err != nil || !regexp.MustCompile(`<sheetData><row r="2" collapsed="1"></row></sheetData>`).Match(empty) {
		t.Errorf("empty sheetData patched = %s (%v)", empty, err)
	}
}

func TestXlsxPatchSheetRejectsASheetWithoutData(t *testing.T) {
	_, err := xlsxPatchSheet([]byte(`<worksheet></worksheet>`), xlsxOutline{collapsed: []int{2}})
	if !errors.Is(err, ErrOutlinePatch) {
		t.Errorf("error = %v, want ErrOutlinePatch", err)
	}

	if _, err := patchOutline([]byte("not a zip"), map[int]xlsxOutline{0: {}}); err == nil {
		t.Error("a corrupt workbook must fail")
	}
}
