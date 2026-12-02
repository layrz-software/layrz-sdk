package reports

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// xlsxwDump is the semantic dump of a workbook, in the schema of testdata/parity/README.md.
type xlsxwDump struct {
	Sheets []xlsxwSheet `json:"sheets"`
}

// xlsxwSheet is the dump of one sheet.
type xlsxwSheet struct {
	Name       string               `json:"name"`
	FreezeRows int                  `json:"freeze_rows"`
	Protected  bool                 `json:"protected"`
	Merges     []string             `json:"merges"`
	Columns    map[string]float64   `json:"columns"`
	Rows       map[string]xlsxwRow  `json:"rows"`
	Cells      map[string]xlsxwCell `json:"cells"`
}

// xlsxwRow is a dumped row that is hidden or grouped.
type xlsxwRow struct {
	Hidden       bool `json:"hidden"`
	OutlineLevel int  `json:"outline_level"`
}

// xlsxwCell is a dumped cell.
type xlsxwCell struct {
	Type      string     `json:"type"`
	Value     any        `json:"value,omitempty"`
	Formula   string     `json:"formula,omitempty"`
	Array     bool       `json:"array,omitempty"`
	Hyperlink string     `json:"hyperlink,omitempty"`
	Style     xlsxwStyle `json:"style"`
}

// xlsxwStyle is the dumped style of a cell.
type xlsxwStyle struct {
	FontName  string  `json:"font_name"`
	FontSize  float64 `json:"font_size"`
	Bold      bool    `json:"bold"`
	FontColor string  `json:"font_color"`
	Fill      *string `json:"fill"`
	HAlign    string  `json:"h_align"`
	VAlign    string  `json:"v_align"`
	Border    string  `json:"border"`
	NumFmt    string  `json:"num_fmt"`
}

// xlsxwXML is the part of a worksheet part that excelize does not expose.
type xlsxwXML struct {
	Protection *struct {
		Sheet string `xml:"sheet,attr"`
	} `xml:"sheetProtection"`
	Pane *struct {
		YSplit float64 `xml:"ySplit,attr"`
	} `xml:"sheetViews>sheetView>pane"`
	Cols []struct {
		Min   int     `xml:"min,attr"`
		Max   int     `xml:"max,attr"`
		Width float64 `xml:"width,attr"`
	} `xml:"cols>col"`
	Rows []struct {
		R       int    `xml:"r,attr"`
		Hidden  string `xml:"hidden,attr"`
		Outline int    `xml:"outlineLevel,attr"`
		Cells   []struct {
			R string `xml:"r,attr"`
			F *struct {
				T string `xml:"t,attr"`
			} `xml:"f"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

// xlsxwRound rounds to 6 decimals like the dump does.
func xlsxwRound(v float64) float64 { return math.RoundToEven(v*1e6) / 1e6 }

// xlsxwOpen reads the workbook bytes with excelize.
func xlsxwOpen(t testing.TB, data []byte) *excelize.File {
	t.Helper()

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("open workbook: %v", err)
	}

	t.Cleanup(func() { _ = f.Close() })

	return f
}

// xlsxwPart returns the content of a zip part of the workbook.
func xlsxwPart(t testing.TB, data []byte, name string) []byte {
	t.Helper()

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}

	for _, zf := range zr.File {
		if zf.Name != name {
			continue
		}

		rc, err := zf.Open()
		if err != nil {
			t.Fatal(err)
		}

		defer func() { _ = rc.Close() }()

		out, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}

		return out
	}

	t.Fatalf("zip part %s not found", name)

	return nil
}

// xlsxwDumpWorkbook reads back a plain workbook produced by this package into the dump schema.
func xlsxwDumpWorkbook(t testing.TB, data []byte) xlsxwDump {
	t.Helper()

	f := xlsxwOpen(t, data)

	var out xlsxwDump

	for i, name := range f.GetSheetList() {
		var parsed xlsxwXML
		if err := xml.Unmarshal(xlsxwPart(t, data, "xl/worksheets/sheet"+strconv.Itoa(i+1)+".xml"), &parsed); err != nil {
			t.Fatal(err)
		}

		out.Sheets = append(out.Sheets, xlsxwDumpSheet(t, f, name, parsed))
	}

	return out
}

// xlsxwDumpSheet dumps one sheet.
func xlsxwDumpSheet(t testing.TB, f *excelize.File, name string, parsed xlsxwXML) xlsxwSheet {
	t.Helper()

	s := xlsxwSheet{
		Name: name, Merges: []string{}, Columns: map[string]float64{}, Rows: map[string]xlsxwRow{},
		Cells: map[string]xlsxwCell{}, Protected: parsed.Protection != nil && parsed.Protection.Sheet != "",
	}

	if parsed.Pane != nil {
		s.FreezeRows = int(parsed.Pane.YSplit)
	}

	for _, c := range parsed.Cols {
		for col := c.Min; col <= c.Max; col++ {
			letters, _ := excelize.ColumnNumberToName(col)
			s.Columns[letters] = xlsxwRound(c.Width)
		}
	}

	arrays := map[string]bool{}

	for _, r := range parsed.Rows {
		if hidden := r.Hidden == "1" || r.Hidden == "true"; hidden || r.Outline > 0 {
			s.Rows[strconv.Itoa(r.R)] = xlsxwRow{Hidden: hidden, OutlineLevel: r.Outline}
		}

		for _, c := range r.Cells {
			arrays[c.R] = c.F != nil && c.F.T == "array"
		}
	}

	s.Merges = xlsxwMerges(t, f, name)
	xlsxwFillCells(t, f, name, arrays, xlsxwCovered(s.Merges), &s)

	return s
}

// xlsxwMerges returns the merged ranges sorted by first row, then first column.
func xlsxwMerges(t testing.TB, f *excelize.File, sheet string) []string {
	t.Helper()

	merges, err := f.GetMergeCells(sheet, true)
	if err != nil {
		t.Fatal(err)
	}

	type rng struct {
		ref      string
		row, col int
	}

	all := make([]rng, 0, len(merges))

	for _, m := range merges {
		c, r, _ := excelize.CellNameToCoordinates(m.GetStartAxis())
		all = append(all, rng{ref: m.GetStartAxis() + ":" + m.GetEndAxis(), row: r, col: c})
	}

	sort.Slice(all, func(i, j int) bool {
		if all[i].row != all[j].row {
			return all[i].row < all[j].row
		}

		return all[i].col < all[j].col
	})

	out := make([]string, 0, len(all))
	for _, r := range all {
		out = append(out, r.ref)
	}

	return out
}

// xlsxwCovered returns the cells that a merge covers without being its first cell. excelize answers a read of one of
// them with the value of the first cell, which the dump must not repeat.
func xlsxwCovered(merges []string) map[string]bool {
	out := map[string]bool{}

	for _, m := range merges {
		first, last, _ := strings.Cut(m, ":")
		c1, r1, _ := excelize.CellNameToCoordinates(first)
		c2, r2, _ := excelize.CellNameToCoordinates(last)

		for r := r1; r <= r2; r++ {
			for c := c1; c <= c2; c++ {
				if axis, _ := excelize.CoordinatesToCellName(c, r); axis != first {
					out[axis] = true
				}
			}
		}
	}

	return out
}

// xlsxwFillCells dumps every cell of the sheet that has a value, a formula or a non-default style.
func xlsxwFillCells(t testing.TB, f *excelize.File, sheet string, arrays, covered map[string]bool, s *xlsxwSheet) {
	t.Helper()

	dim, err := f.GetSheetDimension(sheet)
	if err != nil {
		t.Fatal(err)
	}

	if dim == "" {
		return
	}

	first, last, _ := strings.Cut(dim, ":")
	if last == "" {
		last = first
	}

	c1, r1, _ := excelize.CellNameToCoordinates(first)
	c2, r2, _ := excelize.CellNameToCoordinates(last)

	for r := r1; r <= r2; r++ {
		for c := c1; c <= c2; c++ {
			axis, _ := excelize.CoordinatesToCellName(c, r)
			if cell, ok := xlsxwDumpCell(t, f, sheet, axis, arrays[axis], covered[axis]); ok {
				s.Cells[axis] = cell
			}
		}
	}
}

// xlsxwDumpCell dumps one cell, reporting false when the dump omits it.
func xlsxwDumpCell(t testing.TB, f *excelize.File, sheet, axis string, array, covered bool) (xlsxwCell, bool) {
	t.Helper()

	styleID, err := f.GetCellStyle(sheet, axis)
	if err != nil {
		t.Fatal(err)
	}

	raw, _ := f.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
	formula, _ := f.GetCellFormula(sheet, axis)
	ctype, _ := f.GetCellType(sheet, axis)

	if covered {
		raw, formula = "", ""
	}

	if raw == "" && formula == "" && styleID == 0 {
		return xlsxwCell{}, false
	}

	cell := xlsxwCell{Type: "blank", Style: xlsxwDumpStyle(t, f, styleID)}

	switch {
	case formula != "":
		cell.Type, cell.Formula, cell.Array = "formula", strings.TrimPrefix(formula, "="), array
	case raw != "" && ctype == excelize.CellTypeBool:
		cell.Type, cell.Value = "bool", raw == "1" || strings.EqualFold(raw, "true")
	case raw != "" && (ctype == excelize.CellTypeNumber || ctype == excelize.CellTypeUnset):
		n, _ := strconv.ParseFloat(raw, 64)
		cell.Type, cell.Value = "number", n
	case raw != "":
		cell.Type, cell.Value = "string", raw
	}

	if ok, target, _ := f.GetCellHyperLink(sheet, axis); ok {
		cell.Hyperlink = target
	}

	return cell, true
}

// xlsxwDumpStyle reads a style back into the dump form.
func xlsxwDumpStyle(t testing.TB, f *excelize.File, id int) xlsxwStyle {
	t.Helper()

	st, err := f.GetStyle(id)
	if err != nil {
		t.Fatal(err)
	}

	out := xlsxwStyle{NumFmt: "General", Border: "none"}

	if st.Font != nil {
		out.FontName, out.FontSize, out.Bold = st.Font.Family, st.Font.Size, st.Font.Bold
		out.FontColor = xlsxwColor(st.Font.Color)
	}

	if len(st.Fill.Color) > 0 && st.Fill.Type == "pattern" && st.Fill.Pattern == 1 {
		c := xlsxwColor(st.Fill.Color[0])
		out.Fill = &c
	}

	if st.Alignment != nil {
		out.HAlign, out.VAlign = st.Alignment.Horizontal, st.Alignment.Vertical
	}

	thin := 0

	for _, b := range st.Border {
		if b.Style == 1 {
			thin++
		}
	}

	switch {
	case thin == 4:
		out.Border = "thin"
	case thin > 0:
		out.Border = "mixed"
	}

	switch {
	case st.CustomNumFmt != nil:
		out.NumFmt = *st.CustomNumFmt
	case st.NumFmt == 2:
		out.NumFmt = "0.00"
	}

	return out
}

// xlsxwColor normalises a colour to uppercase RRGGBB.
func xlsxwColor(c string) string {
	c = strings.ToUpper(strings.TrimPrefix(c, "#"))
	if len(c) == 8 {
		c = c[2:]
	}

	return c
}
