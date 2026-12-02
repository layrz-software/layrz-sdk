package reports

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

func TestWriteCellValueStyle(t *testing.T) {
	t.Parallel()

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		t.Fatal(err)
	}

	kinds := map[string]cellValue{
		"A1": {kind: valueBlank},
		"A2": {kind: valueString, text: "x"},
		"A3": {kind: valueNumber, number: 1},
		"A4": {kind: valueBool, boolean: true},
		"A5": {kind: valueFormula, formula: xlsxcompat.Formula{Text: "1+1"}},
		"A6": {kind: valueURL, text: "u", url: xlsxcompat.URL{Target: "http://u.com", Text: "u"}},
	}

	for axis, v := range kinds {
		if _, err := writeCellValue(f, sheet, axis, v, bold); err != nil {
			t.Fatalf("%s: %v", axis, err)
		}

		if got, _ := f.GetCellStyle(sheet, axis); got != bold {
			t.Errorf("%s: style = %d, want %d", axis, got, bold)
		}
	}

	// A valueEmpty touches nothing, not even the style.
	warning, err := writeCellValue(f, sheet, "A7", cellValue{kind: valueEmpty, text: "why"}, bold)
	if err != nil || warning != "why" {
		t.Fatalf("valueEmpty: warning %q err %v", warning, err)
	}

	if got, _ := f.GetCellStyle(sheet, "A7"); got != 0 {
		t.Errorf("valueEmpty: style = %d, want 0", got)
	}
}

func TestWriteCellValueNumbers(t *testing.T) {
	t.Parallel()

	// Expected texts are CPython's f"{x:.16G}", which is what xlsxwriter stores.
	tests := []struct {
		in   float64
		want string
	}{
		{1234567890123456, "1234567890123456"},
		{9007199254740992, "9007199254740992"},
		{0.1 + 0.2, "0.3"},
		{1.0 / 3, "0.3333333333333333"},
		{100, "100"},
		{1e16, "1E+16"},
		{1e-05, "1E-05"},
		{1e22, "1E+22"},
		{123456.789, "123456.789"},
		{-2.5, "-2.5"},
		{0, "0"},
	}

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)

	for i, tc := range tests {
		axis, _ := excelize.CoordinatesToCellName(1, i+1)

		if _, err := writeCellValue(f, sheet, axis, cellValue{kind: valueNumber, number: tc.in}, 0); err != nil {
			t.Fatalf("%v: %v", tc.in, err)
		}

		got, _ := f.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
		if got != tc.want {
			t.Errorf("%v: stored %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := writeCellValue(f, sheet, "B1", cellValue{kind: valueNumber, number: bad}, 0); !errors.Is(err, ErrCellConversion) {
			t.Errorf("%v: err = %v, want ErrCellConversion", bad, err)
		}
	}
}

func TestWriteCellValueStringTruncation(t *testing.T) {
	t.Parallel()

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	long := strings.Repeat("a", xlsxcompat.MaxStringUnits+500)

	if _, err := writeCellValue(f, sheet, "A1", cellValue{kind: valueString, text: long}, 0); err != nil {
		t.Fatal(err)
	}

	got, _ := f.GetCellValue(sheet, "A1")
	if len(got) != xlsxcompat.MaxStringUnits {
		t.Errorf("stored %d units, want %d", len(got), xlsxcompat.MaxStringUnits)
	}

	// A string made of astral characters counts two UTF-16 units each and is cut on a character boundary.
	astral := strings.Repeat("\U0001F600", xlsxcompat.MaxStringUnits)
	if _, err := writeCellValue(f, sheet, "A2", cellValue{kind: valueString, text: astral}, 0); err != nil {
		t.Fatal(err)
	}

	got, _ = f.GetCellValue(sheet, "A2")
	if units := xlsxcompat.UTF16Len(got); units > xlsxcompat.MaxStringUnits || units < xlsxcompat.MaxStringUnits-1 {
		t.Errorf("stored %d UTF-16 units, want about %d", units, xlsxcompat.MaxStringUnits)
	}
}

func TestWriteCellValueFormulas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		token   string
		array   bool
		warning bool
	}{
		{"plain", "=1+1", false, false},
		{"array", "{=SUM(A1:A2)}", true, false},
		{"dynamic is a plain array formula plus a warning", "=SORT(A1:A9)", true, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := excelize.NewFile()

			defer func() { _ = f.Close() }()

			sheet := f.GetSheetName(0)

			v, err := convertRawToken(tc.token)
			if err != nil {
				t.Fatal(err)
			}

			warning, err := writeCellValue(f, sheet, "B2", v, 0)
			if err != nil {
				t.Fatal(err)
			}

			if (warning != "") != tc.warning {
				t.Errorf("warning = %q, want a warning: %v", warning, tc.warning)
			}

			xml := cellSheetXML(t, f)
			if isArray := strings.Contains(xml, `t="array"`); isArray != tc.array {
				t.Errorf("array formula in the XML = %v, want %v\n%s", isArray, tc.array, xml)
			}

			if tc.array && !strings.Contains(xml, `ref="B2"`) {
				t.Errorf("the array formula does not cover B2:\n%s", xml)
			}
		})
	}
}

// cellSheetXML saves the workbook and returns the XML of its first sheet.
func cellSheetXML(t *testing.T, f *excelize.File) string {
	t.Helper()

	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	for _, zf := range zr.File {
		if zf.Name != "xl/worksheets/sheet1.xml" {
			continue
		}

		rc, err := zf.Open()
		if err != nil {
			t.Fatal(err)
		}

		defer func() { _ = rc.Close() }()

		raw, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}

		return string(raw)
	}

	t.Fatal("sheet1.xml not found")

	return ""
}

func TestWriteCellValueHyperlinks(t *testing.T) {
	t.Parallel()

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)

	for axis, token := range map[string]string{
		"A1": "https://x.com/p#frag",
		"A2": "internal:Sheet1!B2",
		"A3": "mailto:a@b.c",
	} {
		v, err := convertRawToken(token)
		if err != nil {
			t.Fatal(err)
		}

		if _, err = writeCellValue(f, sheet, axis, v, 0); err != nil {
			t.Fatal(err)
		}
	}

	for axis, want := range map[string]struct{ text, link string }{
		"A1": {"https://x.com/p#frag", "https://x.com/p#frag"},
		"A2": {"Sheet1!B2", "Sheet1!B2"},
		"A3": {"a@b.c", "mailto:a@b.c"},
	} {
		if got, _ := f.GetCellValue(sheet, axis); got != want.text {
			t.Errorf("%s: text = %q, want %q", axis, got, want.text)
		}

		if ok, link, err := f.GetCellHyperLink(sheet, axis); err != nil || !ok || link != want.link {
			t.Errorf("%s: hyperlink = %v %q %v, want %q", axis, ok, link, err, want.link)
		}
	}
}

func TestWriteCellValueHyperlinkLimit(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("writes 65,530 hyperlinks")
	}

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	link := cellValue{kind: valueURL, text: "t", url: xlsxcompat.URL{Type: xlsxcompat.LinkLocation, Target: "Sheet1!A1", Text: "t"}}

	for i := 1; i <= 65530; i++ {
		axis, _ := excelize.CoordinatesToCellName(1+(i-1)/1000, 1+(i-1)%1000)

		if warning, err := writeCellValue(f, sheet, axis, link, 0); err != nil || warning != "" {
			t.Fatalf("link %d: warning %q err %v", i, warning, err)
		}
	}

	// Link 65,531 is ignored with a warning and its cell stays empty, like xlsxwriter.
	warning, err := writeCellValue(f, sheet, "ZZ1", link, 0)
	if err != nil || warning == "" {
		t.Fatalf("over the limit: warning %q err %v; want a warning and no error", warning, err)
	}

	if got, _ := f.GetCellValue(sheet, "ZZ1"); got != "" {
		t.Errorf("the ignored link wrote %q", got)
	}
}

func TestWriteCellValueUnknownKind(t *testing.T) {
	t.Parallel()

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	if _, err := writeCellValue(f, f.GetSheetName(0), "A1", cellValue{kind: valueKind(99)}, 0); !errors.Is(err, ErrCellConversion) {
		t.Errorf("err = %v, want ErrCellConversion", err)
	}
}

func TestWriteCellValueErrors(t *testing.T) {
	t.Parallel()

	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)

	for name, call := range map[string]func() error{
		"missing sheet": func() error {
			_, err := writeCellValue(f, "nope", "A1", cellValue{kind: valueString, text: "x"}, 0)
			return err
		},
		"bad axis": func() error {
			_, err := writeCellValue(f, sheet, "1A", cellValue{kind: valueBool}, 0)
			return err
		},
		"bad style id": func() error {
			_, err := writeCellValue(f, sheet, "A1", cellValue{kind: valueBlank}, 9999)
			return err
		},
		"bad hyperlink axis": func() error {
			_, err := writeCellValue(f, sheet, "!!", cellValue{kind: valueURL, url: xlsxcompat.URL{Target: "http://x"}}, 0)
			return err
		},
		"bad number axis": func() error {
			_, err := writeCellValue(f, sheet, "!!", cellValue{kind: valueNumber, number: 1}, 0)
			return err
		},
		"bad formula axis": func() error {
			_, err := writeCellValue(f, sheet, "!!", cellValue{kind: valueFormula, formula: xlsxcompat.Formula{Text: "1", Array: true}}, 0)
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
