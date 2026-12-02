package reports

import (
	"fmt"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Python's width estimate: every character of a header counts 1.8 and of a data cell 1.2 character widths.
const (
	xlsxHeaderCharWidth = 1.8
	xlsxCellCharWidth   = 1.2
)

// writeHeaders writes the header block: every header at its place on the grid, merged when it spans more than one
// cell, with the block's border and colours. cells come from LayoutHeaderGrid and are relative to the top of the
// sheet, because the header block always starts on the first row.
func (w *pageWriter) writeHeaders(cells []HeaderCell) error {
	for _, c := range cells {
		if err := w.writeHeader(c); err != nil {
			return fmt.Errorf("header %s: %w", quote(c.Header.Content), err)
		}
	}

	return nil
}

// writeHeader writes one placed header. A single cell is written directly, because merging one cell is invalid; a
// larger one is merged and styled as a whole, so every covered cell gets the border.
func (w *pageWriter) writeHeader(c HeaderCell) error {
	h := c.Header

	v, err := convertRawToken(h.Content)
	if err != nil {
		return err
	}

	style, err := w.book.styles.id(h.EffectiveAlign(), h.EffectiveColor(), h.Bold, "")
	if err != nil {
		return err
	}

	first, err := excelize.CoordinatesToCellName(c.FirstCol+1, c.FirstRow+1)
	if err != nil {
		return err
	}

	if !c.IsSingle() {
		if err := w.mergeStyled(c, first, style); err != nil {
			return err
		}
	}

	warning, err := writeCellValue(w.book.file, w.sheet, first, v, style)
	if err != nil {
		return err
	}

	w.warn(c.FirstRow+1, c.FirstCol+1, warning)
	w.used.add(c.FirstRow+1, c.FirstCol+1)
	w.used.add(c.LastRow+1, c.LastCol+1)

	// A label spread over N columns only needs 1/N of the width in each of them.
	span := c.LastCol - c.FirstCol + 1
	share := float64(utf8.RuneCountInString(v.widthText)) * xlsxHeaderCharWidth / float64(span)
	for col := c.FirstCol; col <= c.LastCol; col++ {
		w.widen(col, share)
	}

	return nil
}

// mergeStyled merges the cell's range and gives every covered cell but the first one the style. The first cell is
// styled by the write that follows, so a value that is not written (a link too long to keep) leaves it untouched, as
// it does in xlsxwriter.
func (w *pageWriter) mergeStyled(c HeaderCell, first string, style int) error {
	last, err := excelize.CoordinatesToCellName(c.LastCol+1, c.LastRow+1)
	if err != nil {
		return err
	}

	if err := w.book.file.MergeCell(w.sheet, first, last); err != nil {
		return err
	}

	if c.LastCol > c.FirstCol {
		start, _ := excelize.CoordinatesToCellName(c.FirstCol+2, c.FirstRow+1)
		end, _ := excelize.CoordinatesToCellName(c.LastCol+1, c.FirstRow+1)

		if err := w.book.file.SetCellStyle(w.sheet, start, end, style); err != nil {
			return err
		}
	}

	if c.LastRow > c.FirstRow {
		start, _ := excelize.CoordinatesToCellName(c.FirstCol+1, c.FirstRow+2)

		return w.book.file.SetCellStyle(w.sheet, start, last, style)
	}

	return nil
}
