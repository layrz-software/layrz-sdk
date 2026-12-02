package reports

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Constants of the xlsxwriter autofit algorithm that the custom-page fit follows.
const (
	// fitPadding is the padding, in pixels, that xlsxwriter adds to the widest cell of a column.
	fitPadding = 7
	// fitMaxDigitWidth is the width in pixels of a digit in the default font, used to convert pixels to a column
	// width.
	fitMaxDigitWidth = 7
	// fitMaxColPixels is the widest column xlsxwriter autofit writes, in pixels.
	fitMaxColPixels = 1790
	// fitMaxColWidth is the widest column excelize accepts, in characters.
	fitMaxColWidth = excelize.MaxColumnWidth
	// fitDateWidth is the pixel width xlsxwriter gives to a date cell.
	fitDateWidth = 68
	// fitTrueWidth and fitFalseWidth are the pixel widths of the Excel texts TRUE and FALSE.
	fitTrueWidth  = 31
	fitFalseWidth = 36
	// fitUnknownRune is the pixel width of a character that is not in the printable ASCII table.
	fitUnknownRune = 8
)

// fitASCIIWidths holds the pixel width of the printable ASCII characters from space (32) to tilde (126), copied from
// xlsxwriter's CHAR_WIDTHS table.
var fitASCIIWidths = [95]int{
	// space ! " # $ % & ' ( ) * + , - . /
	3, 5, 6, 7, 7, 11, 10, 3, 5, 5, 7, 7, 4, 5, 4, 6,
	// 0-9
	7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
	// : ; < = > ? @
	4, 4, 7, 7, 7, 7, 13,
	// A-Z
	9, 8, 8, 9, 7, 7, 9, 9, 4, 5, 8, 6, 12, 10, 10, 8, 10, 8, 7, 7, 9, 9, 13, 8, 7, 7,
	// [ \ ] ^ _ `
	5, 6, 5, 7, 7, 4,
	// a-z
	7, 8, 6, 8, 8, 5, 7, 8, 4, 4, 7, 4, 12, 8, 8, 8, 8, 5, 6, 5, 8, 7, 11, 7, 7, 6,
	// { | } ~
	5, 7, 5, 7,
}

// pixelWidth returns the width in pixels of s, like xlsxwriter's xl_pixel_width: every character counts for its
// table entry, or fitUnknownRune when it is not printable ASCII.
func pixelWidth(s string) int {
	n := 0

	for _, r := range s {
		if r >= ' ' && r <= '~' {
			n += fitASCIIWidths[r-' ']
		} else {
			n += fitUnknownRune
		}
	}

	return n
}

// textPixelWidth returns the width of the widest line of s.
func textPixelWidth(s string) int {
	w := 0
	for line := range strings.SplitSeq(s, "\n") {
		w = max(w, pixelWidth(line))
	}

	return w
}

// isBuiltinDateFormat reports whether id is one of the number formats that Excel defines for dates and times.
func isBuiltinDateFormat(id int) bool {
	return (id >= 14 && id <= 22) || (id >= 45 && id <= 47)
}

// cellPixelWidth returns the width in pixels xlsxwriter's autofit would give the cell at axis, or 0 when the cell
// does not count: a formula (xlsxwriter measures its cached value, which is 0 for the Go engine's counterpart), an
// error or an empty cell.
func cellPixelWidth(f *excelize.File, sheet, axis string) (int, error) {
	t, err := f.GetCellType(sheet, axis)
	if err != nil {
		return 0, fmt.Errorf("cell type %s: %w", axis, err)
	}

	formula, err := f.GetCellFormula(sheet, axis)
	if err != nil {
		return 0, fmt.Errorf("cell formula %s: %w", axis, err)
	}

	if formula != "" {
		return 0, nil
	}

	raw, err := f.GetCellValue(sheet, axis, excelize.Options{RawCellValue: true})
	if err != nil {
		return 0, fmt.Errorf("cell value %s: %w", axis, err)
	}

	switch t {
	case excelize.CellTypeInlineString, excelize.CellTypeSharedString:
		return textPixelWidth(raw), nil
	case excelize.CellTypeBool:
		if raw == "1" || strings.EqualFold(raw, "true") {
			return fitTrueWidth, nil
		}

		return fitFalseWidth, nil
	case excelize.CellTypeDate:
		return fitDateWidth, nil
	case excelize.CellTypeNumber, excelize.CellTypeUnset:
		if raw == "" {
			return 0, nil
		}

		if isDateCell(f, sheet, axis) {
			return fitDateWidth, nil
		}

		return fitMaxDigitWidth * len(raw), nil
	default:
		return 0, nil
	}
}

// isDateCell reports whether the cell has one of the built-in date number formats, which is how excelize stores a
// time.Time. A custom date format is not recognised.
func isDateCell(f *excelize.File, sheet, axis string) bool {
	id, err := f.GetCellStyle(sheet, axis)
	if err != nil || id == 0 {
		return false
	}

	style, err := f.GetStyle(id)
	if err != nil || style == nil {
		return false
	}

	return isBuiltinDateFormat(style.NumFmt)
}

// mergedSkips returns the set of cells that belong to a merged range without being its top-left cell. excelize reads
// the value of the anchor for every cell of a range, whereas xlsxwriter stores the text in the anchor only.
func mergedSkips(f *excelize.File, sheet string) (map[[2]int]bool, error) {
	merges, err := f.GetMergeCells(sheet)
	if err != nil {
		return nil, fmt.Errorf("merged ranges: %w", err)
	}

	skip := map[[2]int]bool{}

	for _, m := range merges {
		c1, r1, err := excelize.CellNameToCoordinates(m.GetStartAxis())
		if err != nil {
			return nil, fmt.Errorf("merged range %s: %w", m.GetStartAxis(), err)
		}

		c2, r2, err := excelize.CellNameToCoordinates(m.GetEndAxis())
		if err != nil {
			return nil, fmt.Errorf("merged range %s: %w", m.GetEndAxis(), err)
		}

		for c := c1; c <= c2; c++ {
			for r := r1; r <= r2; r++ {
				if c != c1 || r != r1 {
					skip[[2]int{c, r}] = true
				}
			}
		}
	}

	return skip, nil
}

// columnWidth converts the widest content of a column, in pixels, to the column width xlsxwriter writes: padding
// added, capped, then converted with the width of a digit. It returns false when no width is written, which is the
// case for an empty column only: xlsxwriter stores the padded width even when it equals the default.
func columnWidth(contentPixels int) (float64, bool) {
	if contentPixels <= 0 {
		return 0, false
	}

	px := min(contentPixels+fitPadding, fitMaxColPixels)
	return min(float64(px*256/fitMaxDigitWidth)/256.0, fitMaxColWidth), true
}
