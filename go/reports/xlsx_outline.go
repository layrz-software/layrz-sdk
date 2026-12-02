package reports

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

// ErrOutlinePatch is wrapped by the error returned when the outline attributes cannot be added to a sheet of the
// workbook that excelize wrote. It signals a bug or an incompatible excelize version, never bad input.
var ErrOutlinePatch = errors.New("reports: cannot patch the row outline")

// xlsxOutline describes the outline attributes a sheet needs on top of what excelize writes.
type xlsxOutline struct {
	// collapsed lists the 1-based sheet rows that carry collapsed="1": every data row that is not compact, on a
	// page that has at least one compact row. The header block is never listed.
	collapsed []int
}

var (
	// xlsxFormatPrRe matches the opening (or empty) sheetFormatPr tag.
	xlsxFormatPrRe = regexp.MustCompile(`<sheetFormatPr([^>]*?)(/?)>`)
	// xlsxRowRe matches the opening (or empty) tag of a row, capturing its number.
	xlsxRowRe = regexp.MustCompile(`<row r="(\d+)"([^>]*?)(/?)>`)
)

// patchOutline adds the outline attributes xlsxwriter writes and excelize has no API for: outlineLevelRow="1" on the
// sheetFormatPr of every sheet in plans, and collapsed="1" on the rows the plan lists. plans is keyed by the 0-based
// sheet position. Excel needs outlineLevelRow to draw the outline gutter.
//
// Only the worksheet parts of the planned sheets are rewritten, and they keep their name, position and compression
// method; every other zip entry is copied byte for byte. The patch is idempotent: attributes that are already there
// are left alone, and when nothing changes the input is returned as it is.
func patchOutline(raw []byte, plans map[int]xlsxOutline) ([]byte, error) {
	if len(plans) == 0 {
		return raw, nil
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("outline: open workbook: %w", err)
	}

	parts := make(map[string]xlsxOutline, len(plans))
	for idx, plan := range plans {
		parts["xl/worksheets/sheet"+strconv.Itoa(idx+1)+".xml"] = plan
	}

	var out bytes.Buffer

	zw := zip.NewWriter(&out)
	changed := false

	for _, zf := range zr.File {
		plan, ok := parts[zf.Name]
		if !ok {
			if err := zw.Copy(zf); err != nil {
				return nil, fmt.Errorf("outline: copy %s: %w", zf.Name, err)
			}

			continue
		}

		did, err := xlsxPatchPart(zw, zf, plan)
		if err != nil {
			return nil, err
		}

		changed = changed || did
	}

	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("outline: close workbook: %w", err)
	}

	if !changed {
		return raw, nil
	}

	return out.Bytes(), nil
}

// xlsxPatchPart writes the worksheet part zf to zw, patched when the plan changes it, and reports whether it did.
func xlsxPatchPart(zw *zip.Writer, zf *zip.File, plan xlsxOutline) (bool, error) {
	rc, err := zf.Open()
	if err != nil {
		return false, fmt.Errorf("outline: open %s: %w", zf.Name, err)
	}

	src, err := io.ReadAll(rc)
	_ = rc.Close()

	if err != nil {
		return false, fmt.Errorf("outline: read %s: %w", zf.Name, err)
	}

	patched, err := xlsxPatchSheet(src, plan)
	if err != nil {
		return false, fmt.Errorf("outline: %s: %w", zf.Name, err)
	}

	if bytes.Equal(patched, src) {
		return false, zw.Copy(zf)
	}

	w, err := zw.CreateHeader(&zip.FileHeader{Name: zf.Name, Method: zf.Method, Modified: zf.Modified})
	if err != nil {
		return false, fmt.Errorf("outline: write %s: %w", zf.Name, err)
	}

	if _, err := w.Write(patched); err != nil {
		return false, fmt.Errorf("outline: write %s: %w", zf.Name, err)
	}

	return true, nil
}

// xlsxPatchSheet applies the plan to the XML of one worksheet.
func xlsxPatchSheet(src []byte, plan xlsxOutline) ([]byte, error) {
	out, err := xlsxPatchFormatPr(src)
	if err != nil {
		return nil, err
	}

	present := map[int]bool{}
	want := make(map[int]bool, len(plan.collapsed))

	for _, r := range plan.collapsed {
		want[r] = true
	}

	out = xlsxRowRe.ReplaceAllFunc(out, func(tag []byte) []byte {
		m := xlsxRowRe.FindSubmatch(tag)
		n, _ := strconv.Atoi(string(m[1]))
		present[n] = true

		if !want[n] || bytes.Contains(tag, []byte(" collapsed=")) {
			return tag
		}

		end := len(tag) - 1 - len(m[3])

		return append(append(append([]byte{}, tag[:end]...), ` collapsed="1"`...), tag[end:]...)
	})

	for _, r := range plan.collapsed {
		if !present[r] {
			if out, err = xlsxInsertRow(out, r); err != nil {
				return nil, err
			}
		}
	}

	return out, nil
}

// xlsxPatchFormatPr adds outlineLevelRow="1" to the sheetFormatPr element, creating the element when excelize left it
// out (it sits before cols, or before sheetData when there are no cols).
func xlsxPatchFormatPr(src []byte) ([]byte, error) {
	if loc := xlsxFormatPrRe.FindSubmatchIndex(src); loc != nil {
		if bytes.Contains(src[loc[0]:loc[1]], []byte("outlineLevelRow=")) {
			return src, nil
		}

		return xlsxInsert(src, loc[3], ` outlineLevelRow="1"`), nil
	}

	const element = `<sheetFormatPr defaultRowHeight="15" outlineLevelRow="1"/>`

	for _, anchor := range []string{"<cols>", "<sheetData"} {
		if i := bytes.Index(src, []byte(anchor)); i >= 0 {
			return xlsxInsert(src, i, element), nil
		}
	}

	return nil, fmt.Errorf("%w: no sheetData element", ErrOutlinePatch)
}

// xlsxInsertRow adds an empty row element for the 1-based sheet row r, which excelize does not write for a row
// without cells, keeping the rows in order.
func xlsxInsertRow(src []byte, r int) ([]byte, error) {
	row := `<row r="` + strconv.Itoa(r) + `" collapsed="1"></row>`

	for _, m := range xlsxRowRe.FindAllSubmatchIndex(src, -1) {
		if n, _ := strconv.Atoi(string(src[m[2]:m[3]])); n > r {
			return xlsxInsert(src, m[0], row), nil
		}
	}

	if i := bytes.Index(src, []byte("</sheetData>")); i >= 0 {
		return xlsxInsert(src, i, row), nil
	}

	if i := bytes.Index(src, []byte("<sheetData/>")); i >= 0 {
		const empty = "<sheetData/>"

		return append(append(append([]byte{}, src[:i]...), "<sheetData>"+row+"</sheetData>"...), src[i+len(empty):]...), nil
	}

	return nil, fmt.Errorf("%w: no sheetData element", ErrOutlinePatch)
}

// xlsxInsert returns src with text inserted at the byte offset at.
func xlsxInsert(src []byte, at int, text string) []byte {
	out := make([]byte, 0, len(src)+len(text))

	return append(append(append(out, src[:at]...), text...), src[at:]...)
}
