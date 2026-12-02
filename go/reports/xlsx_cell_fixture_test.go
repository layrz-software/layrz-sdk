package reports

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// cellFixtureDefinition is the part of a parity definition file that the cell layer needs.
type cellFixtureDefinition struct {
	Pages []struct {
		Name    string `json:"name"`
		Headers []struct {
			Content any `json:"content"`
		} `json:"headers"`
		Rows []struct {
			Content []ReportCol `json:"content"`
		} `json:"rows"`
	} `json:"pages"`
}

// cellFixtureDump is the part of an XLSX dump file that the cell layer needs.
type cellFixtureDump struct {
	Sheets []struct {
		Name  string                     `json:"name"`
		Cells map[string]cellFixtureCell `json:"cells"`
	} `json:"sheets"`
}

// cellFixtureCell is one dumped cell.
type cellFixtureCell struct {
	Type      string `json:"type"`
	RawValue  any    `json:"value"`
	Formula   string `json:"formula"`
	Array     bool   `json:"array"`
	Hyperlink string `json:"hyperlink"`
	Style     struct {
		NumFmt string `json:"num_fmt"`
	} `json:"style"`
}

// cellLoadFixture reads the definition and the dump of a parity case.
func cellLoadFixture(t *testing.T, name string) (cellFixtureDefinition, cellFixtureDump) {
	t.Helper()

	var (
		def  cellFixtureDefinition
		dump cellFixtureDump
	)

	for suffix, target := range map[string]any{".definition.json": &def, ".xlsxdump.json": &dump} {
		raw, err := os.ReadFile(filepath.Join("testdata", "parity", name+suffix))
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}

		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()

		if err := dec.Decode(target); err != nil {
			t.Fatalf("decode %s%s: %v", name, suffix, err)
		}
	}

	return def, dump
}

// cellFixtureContent turns the JSON of a DATETIME cell into the time.Time the exporter requires.
func cellFixtureContent(t *testing.T, c ReportCol) ReportCol {
	t.Helper()

	s, ok := c.Content.(string)
	if c.DataType != DataTypeDatetime || !ok {
		return c
	}

	ts, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}

	c.Content = ts

	return c
}

// cellProbe writes v at A1 of a fresh workbook and reads the cell back as the same vocabulary the dump uses.
type cellProbe struct {
	typ       string
	value     string
	formula   string
	hyperlink string
	warning   string
}

// cellWriteProbe writes v to axis of sheet and reads it back.
func cellWriteProbe(t *testing.T, f *excelize.File, sheet, axis string, v cellValue) cellProbe {
	t.Helper()

	styleID := cellStyle(t, f, v.numFmt)

	warning, err := writeCellValue(f, sheet, axis, v, styleID)
	if err != nil {
		t.Fatalf("writeCellValue(%s): %v", axis, err)
	}

	p := cellProbe{warning: warning}

	if p.formula, err = f.GetCellFormula(sheet, axis); err != nil {
		t.Fatal(err)
	}

	raw, err := f.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatal(err)
	}

	ct, err := f.GetCellType(sheet, axis)
	if err != nil {
		t.Fatal(err)
	}

	switch {
	case p.formula != "":
		p.typ = "formula"
	case ct == excelize.CellTypeBool:
		p.typ, p.value = "bool", raw
	case ct == excelize.CellTypeUnset && raw != "":
		p.typ, p.value = "number", raw
	case raw != "":
		p.typ, p.value = "string", raw
	default:
		p.typ = "blank"
	}

	if ok, target, err := f.GetCellHyperLink(sheet, axis); err != nil {
		t.Fatal(err)
	} else if ok {
		p.hyperlink = target
	}

	return p
}

// cellStyle returns a style that carries numFmt, creating it on demand. An empty numFmt is the General format.
func cellStyle(t *testing.T, f *excelize.File, numFmt string) int {
	t.Helper()

	st := &excelize.Style{}
	if numFmt != "" {
		st.CustomNumFmt = &numFmt
	}

	id, err := f.NewStyle(st)
	if err != nil {
		t.Fatalf("NewStyle: %v", err)
	}

	return id
}

// cellCompare checks a probe against a dumped cell.
func cellCompare(t *testing.T, axis string, v cellValue, p cellProbe, want cellFixtureCell) {
	t.Helper()

	if v.kind == valueEmpty {
		t.Fatalf("%s: unexpected valueEmpty for a cell that the dump contains", axis)
	}

	if p.typ != want.Type {
		t.Fatalf("%s: type = %q, want %q (probe %+v)", axis, p.typ, want.Type, p)
	}

	switch want.Type {
	case "string":
		if got, _ := want.RawValue.(string); p.value != got {
			t.Errorf("%s: value = %q, want %q", axis, p.value, got)
		}
	case "number":
		cellCompareNumber(t, axis, p.value, want.RawValue)
	case "bool":
		if b, _ := want.RawValue.(bool); (p.value == "1") != b {
			t.Errorf("%s: value = %q, want %v", axis, p.value, b)
		}
	case "formula":
		if p.formula != want.Formula || v.formula.Array != want.Array {
			t.Errorf("%s: formula %q array %v, want %q array %v", axis, p.formula, v.formula.Array, want.Formula, want.Array)
		}
	}

	if p.hyperlink != want.Hyperlink {
		t.Errorf("%s: hyperlink = %q, want %q", axis, p.hyperlink, want.Hyperlink)
	}

	wantFmt := want.Style.NumFmt
	if wantFmt == "General" {
		wantFmt = ""
	}

	if v.numFmt != wantFmt {
		t.Errorf("%s: numFmt = %q, want %q", axis, v.numFmt, wantFmt)
	}
}

// cellCompareNumber compares a written number with a dumped one.
func cellCompareNumber(t *testing.T, axis, got string, want any) {
	t.Helper()

	n, ok := want.(json.Number)
	if !ok {
		t.Fatalf("%s: dumped number is %T", axis, want)
	}

	wf, _ := n.Float64()

	gf, err := strconv.ParseFloat(got, 64)
	if err != nil || gf != wf {
		t.Errorf("%s: number = %q, want %v", axis, got, wf)
	}
}

func TestCellFixtureConversions(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"conversions", "formulas_and_urls"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			def, dump := cellLoadFixture(t, name)
			f := excelize.NewFile()

			defer func() { _ = f.Close() }()

			sheet := f.GetSheetName(0)
			page, cells := def.Pages[0], dump.Sheets[0].Cells

			for i, row := range page.Rows {
				col := cellFixtureContent(t, row.Content[0])
				axis := "A" + strconv.Itoa(i+2)

				v, _, err := convertDataCell(col)
				if err != nil {
					t.Fatalf("%s: convertDataCell(%#v): %v", axis, col.Content, err)
				}

				want, present := cells[axis]
				if !present {
					cellCheckAbsent(t, axis, v, f, sheet)

					continue
				}

				cellCompare(t, axis, v, cellWriteProbe(t, f, sheet, axis, v), want)
			}
		})
	}
}

// cellCheckAbsent verifies a cell that the dump does not contain: it must be a valueEmpty with a warning, and writing
// it must leave the cell untouched.
func cellCheckAbsent(t *testing.T, axis string, v cellValue, f *excelize.File, sheet string) {
	t.Helper()

	if v.kind != valueEmpty {
		t.Fatalf("%s: absent from the dump but kind = %d", axis, v.kind)
	}

	warning, err := writeCellValue(f, sheet, axis, v, 0)
	if err != nil || warning == "" {
		t.Fatalf("%s: warning %q, err %v; want a warning and no error", axis, warning, err)
	}

	if raw, _ := f.GetCellValue(sheet, axis); raw != "" {
		t.Errorf("%s: cell holds %q, want it empty", axis, raw)
	}

	if len(v.widthText) != 2100 {
		t.Errorf("%s: widthText length = %d, want 2100", axis, len(v.widthText))
	}
}

func TestCellFixtureHeaderTokens(t *testing.T) {
	t.Parallel()

	def, dump := cellLoadFixture(t, "formulas_and_urls")
	f := excelize.NewFile()

	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	headers, cells := def.Pages[1].Headers, dump.Sheets[1].Cells

	for i, h := range headers {
		axis, _ := excelize.CoordinatesToCellName(i+1, 1)

		v, err := convertRawToken(h.Content)
		if err != nil {
			t.Fatalf("%s: convertRawToken(%#v): %v", axis, h.Content, err)
		}

		cellCompare(t, axis, v, cellWriteProbe(t, f, sheet, axis, v), cells[axis])
	}
}
