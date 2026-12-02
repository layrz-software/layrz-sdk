package reports

import (
	"fmt"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// maxColumnWidth is the widest column Excel allows, in characters.
const maxColumnWidth = excelize.MaxColumnWidth

// xlsxBook is the state shared by all the pages of one workbook.
type xlsxBook struct {
	file     *excelize.File
	styles   *xlsxStyles
	warnings []Warning
	// outline holds, by 0-based sheet position, the sheets that need the post-write outline patch.
	outline map[int]xlsxOutline
}

// pageWriter renders one ReportPage onto its sheet.
type pageWriter struct {
	book  *xlsxBook
	page  *ReportPage
	sheet string
	// sizes is the widest content seen in each 0-based column, in Python's character estimate.
	sizes map[int]float64
	// used is the range of the cells the page wrote.
	used xlsxBounds
}

// xlsxBounds is the smallest range that holds every cell written to a sheet, in 1-based coordinates. The zero value
// is an empty range.
type xlsxBounds struct {
	minRow, maxRow, minCol, maxCol int
}

// add extends the range to hold the cell at the 1-based (row, col).
func (b *xlsxBounds) add(row, col int) {
	if b.maxRow == 0 {
		*b = xlsxBounds{minRow: row, maxRow: row, minCol: col, maxCol: col}

		return
	}

	b.minRow, b.maxRow = min(b.minRow, row), max(b.maxRow, row)
	b.minCol, b.maxCol = min(b.minCol, col), max(b.maxCol, col)
}

// ref returns the range in A1 notation, or false when no cell was written.
func (b xlsxBounds) ref() (string, bool) {
	if b.maxRow == 0 {
		return "", false
	}

	first, err := excelize.CoordinatesToCellName(b.minCol, b.minRow)
	if err != nil {
		return "", false
	}

	last, err := excelize.CoordinatesToCellName(b.maxCol, b.maxRow)
	if err != nil || last == first {
		return first, err == nil
	}

	return first + ":" + last, true
}

// warn records a warning about the cell at the 1-based (row, col). An empty message records nothing.
func (w *pageWriter) warn(row, col int, message string) {
	if message == "" {
		return
	}

	w.book.warnings = append(w.book.warnings, Warning{Page: w.page.Name, Row: row, Col: col, Message: message})
}

// widen raises the width estimate of the 0-based column col to size when it is larger.
func (w *pageWriter) widen(col int, size float64) {
	w.sizes[col] = max(w.sizes[col], size)
}

// writeReportPage renders a validated page onto sheet: the header block, the pane, the data rows, the protection and
// the column widths.
func (b *xlsxBook) writeReportPage(page *ReportPage, sheet string) error {
	w := &pageWriter{book: b, page: page, sheet: sheet, sizes: make(map[int]float64)}

	cells, depth, width, err := LayoutHeaderGrid(page.ResolvedHeaderRows())
	if err != nil {
		return err
	}

	// A page without headers still leaves the first sheet row blank, as it always has.
	offset := max(depth, 1)

	if page.FreezeHeader {
		if err := w.freeze(offset); err != nil {
			return err
		}
	}

	if err := w.writeHeaders(cells); err != nil {
		return err
	}

	w.checkWidth(width)

	protect, err := w.writeRows(offset)
	if err != nil {
		return err
	}

	if err := w.planOutline(offset); err != nil {
		return err
	}

	if protect {
		// One locked cell protects the whole sheet, as in Python: every cell is locked by default.
		err = b.file.ProtectSheet(sheet, &excelize.SheetProtectionOptions{SelectLockedCells: true, SelectUnlockedCells: true})
		if err != nil {
			return fmt.Errorf("protect sheet: %w", err)
		}
	}

	if err := w.writeWidths(); err != nil {
		return err
	}

	return w.setDimension()
}

// setDimension records the used range in the sheet, which excelize does not do by itself. Readers that stream a
// sheet, such as openpyxl in read-only mode, rely on it to know how much to read.
func (w *pageWriter) setDimension() error {
	ref, ok := w.used.ref()
	if !ok {
		return nil
	}

	if err := w.book.file.SetSheetDimension(w.sheet, ref); err != nil {
		return fmt.Errorf("set dimension: %w", err)
	}

	return nil
}

// freeze freezes the first rows rows of the sheet.
func (w *pageWriter) freeze(rows int) error {
	panes := &excelize.Panes{
		Freeze: true, YSplit: rows, TopLeftCell: fmt.Sprintf("A%d", rows+1), ActivePane: "bottomLeft",
	}
	if err := w.book.file.SetPanes(w.sheet, panes); err != nil {
		return fmt.Errorf("freeze header: %w", err)
	}

	return nil
}

// checkWidth warns when the headers declare a number of columns that differs from the widest row.
func (w *pageWriter) checkWidth(declared int) {
	widest := 0
	for _, row := range w.page.Rows {
		widest = max(widest, len(row.Content))
	}

	if declared != 0 && widest != 0 && widest != declared {
		w.warn(0, 0, fmt.Sprintf("headers declare %d column(s) but the widest row has %d cell(s)", declared, widest))
	}
}

// writeRows writes the data rows below the header block, which is offset rows high, and reports whether any cell is
// locked. A compact row is grouped (outline level 1) and hidden.
func (w *pageWriter) writeRows(offset int) (protect bool, err error) {
	for i, row := range w.page.Rows {
		sheetRow := i + offset + 1

		for j, cell := range row.Content {
			if err := w.writeCell(sheetRow, j+1, cell); err != nil {
				return false, fmt.Errorf("row %d, column %d: %w", sheetRow, j+1, err)
			}

			protect = protect || cell.Lock
		}

		if row.Compact {
			if err := w.compact(sheetRow); err != nil {
				return false, err
			}
		}
	}

	return protect, nil
}

// planOutline records what patchOutline must add to the sheet: xlsxwriter marks every non-compact data row as
// collapsed, and the sheet as having outline rows, whenever the page has a compact row.
func (w *pageWriter) planOutline(offset int) error {
	plan := xlsxOutline{}
	compact := false

	for i, row := range w.page.Rows {
		if row.Compact {
			compact = true

			continue
		}

		plan.collapsed = append(plan.collapsed, i+offset+1)
	}

	if !compact {
		return nil
	}

	idx, err := w.book.file.GetSheetIndex(w.sheet)
	if err != nil {
		return err
	}

	if w.book.outline == nil {
		w.book.outline = make(map[int]xlsxOutline)
	}

	w.book.outline[idx] = plan

	return nil
}

// compact groups the sheet row under the next one and hides it. Excel needs the outline attributes of the sheet to
// draw the group; see Report.Write for what is written and what is not.
func (w *pageWriter) compact(sheetRow int) error {
	f := w.book.file

	if err := f.SetRowOutlineLevel(w.sheet, sheetRow, 1); err != nil {
		return fmt.Errorf("group row %d: %w", sheetRow, err)
	}

	if err := f.SetRowVisible(w.sheet, sheetRow, false); err != nil {
		return fmt.Errorf("hide row %d: %w", sheetRow, err)
	}

	return nil
}

// writeCell converts and writes the data cell at the 1-based (row, col), records its warnings and widens its column.
func (w *pageWriter) writeCell(row, col int, cell ReportCol) error {
	v, fallback, err := convertDataCell(cell)
	if err != nil {
		return err
	}

	w.warn(row, col, fallback)

	style, err := w.book.styles.id(cell.EffectiveAlign(), cell.EffectiveColor(), cell.Bold, v.numFmt)
	if err != nil {
		return err
	}

	axis, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return err
	}

	warning, err := writeCellValue(w.book.file, w.sheet, axis, v, style)
	if err != nil {
		return err
	}

	w.warn(row, col, warning)
	w.used.add(row, col)
	w.widen(col-1, float64(utf8.RuneCountInString(v.widthText))*xlsxCellCharWidth)

	return nil
}

// writeWidths sets the width of every column the page wrote to. A width Excel cannot hold is clamped to 255 and
// reported as a warning, where xlsxwriter writes an invalid file.
func (w *pageWriter) writeWidths() error {
	for col, size := range w.sizes {
		width := xlsxcompat.ColumnWidth(size)

		name, err := excelize.ColumnNumberToName(col + 1)
		if err != nil {
			return err
		}

		if width > maxColumnWidth {
			w.warn(0, col+1, fmt.Sprintf("column %s needs a width of %.6g, clamped to the maximum of %d",
				name, width, maxColumnWidth))

			width = maxColumnWidth
		}

		if err := w.book.file.SetColWidth(w.sheet, name, name, width); err != nil {
			return fmt.Errorf("set width of column %s: %w", name, err)
		}
	}

	return nil
}
