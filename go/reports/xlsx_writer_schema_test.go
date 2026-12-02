package reports

import (
	"archive/zip"
	"bytes"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// xlsxwRGBAttr finds every rgb attribute of an XML part.
var xlsxwRGBAttr = regexp.MustCompile(`\brgb="([^"]*)"`)

// xlsxwARGB is the only form the OOXML schema (ST_UnsignedIntHex, 4 bytes) accepts for an rgb attribute.
var xlsxwARGB = regexp.MustCompile(`^[0-9A-Fa-f]{8}$`)

// xlsxwAssertARGB opens the workbook as a zip and fails for every rgb attribute of the stylesheet and of the sheets that
// is not 8 hex digits. It returns how many rgb attributes it checked.
func xlsxwAssertARGB(t *testing.T, data []byte) int {
	t.Helper()

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}

	checked := 0

	for _, f := range zr.File {
		sheet, _ := filepath.Match("xl/worksheets/sheet*.xml", f.Name)
		if f.Name != "xl/styles.xml" && !sheet {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}

		body, err := io.ReadAll(rc)
		_ = rc.Close()

		if err != nil {
			t.Fatalf("read %s: %v", f.Name, err)
		}

		for _, m := range xlsxwRGBAttr.FindAllStringSubmatch(string(body), -1) {
			checked++

			if !xlsxwARGB.MatchString(m[1]) {
				t.Errorf("%s: rgb=%q is not 8 hex digits", f.Name, m[1])
			}
		}
	}

	return checked
}

// xlsxwEveryFeature returns a report with headers, merges, every data type, dark and light colours, a locked cell and a
// compact row.
func xlsxwEveryFeature(t *testing.T) Report {
	t.Helper()

	page := xlsxwGrouped(t, true)
	page.Name = "Features"
	page.Headers[0].Color = "#000000"
	page.Headers[1].Color = "#FFFFFF"

	cell := func(content any, dt ReportDataType, color string) ReportCol {
		c := NewReportCol(content)
		c.DataType = dt
		c.Color = color
		c.Bold = true
		c.Align = enums.TextAlignmentRight

		return c
	}

	locked := cell("locked", DataTypeStr, "#FFFFFF")
	locked.Lock = true

	page.Rows = append(page.Rows,
		ReportRow{Content: []ReportCol{
			cell("dark", DataTypeStr, "#101010"), cell(3, DataTypeInt, "#FAFAFA"), cell(1.5, DataTypeFloat, "#336699"),
		}},
		ReportRow{Content: []ReportCol{
			cell(true, DataTypeBool, "#FFEEAA"), cell(2.5, DataTypeCurrency, "#00FF00"), locked,
		}},
		ReportRow{Compact: true, Content: []ReportCol{cell("compact", DataTypeStr, "#ABCDEF")}},
	)

	return Report{Name: "features", Pages: []Page{page}}
}

func TestWriteEmitsOnlyValidColours(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwEveryFeature(t), ExportOptions{})

	if n := xlsxwAssertARGB(t, data); n == 0 {
		t.Error("no rgb attribute found: the check proves nothing")
	}
}

func TestWriteFixturesEmitOnlyValidColours(t *testing.T) {
	for _, name := range xlsxwFixtureCases {
		t.Run(name, func(t *testing.T) {
			report := jsonLoadDefinition(t, filepath.Join("testdata", "parity", name+".definition.json"))

			var buf bytes.Buffer
			if _, err := report.Write(&buf, ExportOptions{}); err != nil {
				t.Fatalf("Write: %v", err)
			}

			xlsxwAssertARGB(t, buf.Bytes())
		})
	}
}

func TestWriteBorderHasAnExplicitColour(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwEveryFeature(t), ExportOptions{})

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range zr.File {
		if f.Name != "xl/styles.xml" {
			continue
		}

		rc, _ := f.Open()
		body, _ := io.ReadAll(rc)
		_ = rc.Close()

		if strings.Contains(string(body), `rgb="FF"`) {
			t.Error("styles.xml still holds a border colour without a value")
		}

		if !strings.Contains(string(body), `<left style="thin"><color rgb="FF000000">`) {
			t.Error("styles.xml has no thin border with colour FF000000")
		}
	}
}

func TestWriteEncryptedIsAnOfficeContainer(t *testing.T) {
	data, _ := xlsxwWrite(t, xlsxwEveryFeature(t), ExportOptions{Password: "Passw0rd"})

	// An encrypted workbook is an OLE container, not a zip, so the colour check cannot read it directly. The bytes are
	// kept for a cross-reader (msoffcrypto + openpyxl) when LAYRZ_PARITY_XLSX_DIR is set.
	if bytes.HasPrefix(data, []byte("PK")) {
		t.Fatal("the workbook is not encrypted")
	}

	xlsxwKeepForCrossRead(t, "encrypted_features", data)
}
