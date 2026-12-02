package reports

// HeaderCell is a header placed on the sheet grid, in zero-indexed coordinates relative to the header block. The
// range is inclusive on both ends.
type HeaderCell struct {
	// Header is the placed header.
	Header ReportHeader
	// FirstRow is the top row of the cell.
	FirstRow int
	// FirstCol is the leftmost column of the cell.
	FirstCol int
	// LastRow is the bottom row of the cell.
	LastRow int
	// LastCol is the rightmost column of the cell.
	LastCol int
}

// IsSingle reports whether the cell covers exactly one sheet cell, which spreadsheet writers refuse to merge.
func (c HeaderCell) IsSingle() bool {
	return c.FirstRow == c.LastRow && c.FirstCol == c.LastCol
}

// gridPos is a position on the header grid.
type gridPos struct{ row, col int }

// LayoutHeaderGrid places every header on an absolute grid, HTML-table style.
//
// Rows are walked top to bottom with a column cursor that skips the cells already claimed by a rowspan from a row
// above, so callers only list the headers that actually start on each row. It returns the placed cells in row-major
// order of appearance, the number of header rows (depth) and the number of columns (width).
//
// It fails with an error wrapping ErrHeaderLayout when the definition overlaps, leaves a hole, or declares a rowspan
// that overflows the header block. Zero rows give no cells and a zero depth and width; rows that are all empty give
// no cells and a zero width.
func LayoutHeaderGrid(rows [][]ReportHeader) (cells []HeaderCell, depth, width int, err error) {
	depth = len(rows)
	if depth == 0 {
		return nil, 0, 0, nil
	}

	occupied := make(map[gridPos]int) // position -> index in cells of the header that claims it

	for r, row := range rows {
		col := 0

		for _, h := range row {
			for hasPos(occupied, r, col) {
				col++ // claimed by a rowspan from a row above
			}

			cell := HeaderCell{
				Header: h, FirstRow: r, FirstCol: col,
				LastRow: r + h.EffectiveRowspan() - 1, LastCol: col + h.EffectiveColspan() - 1,
			}

			if cell.LastRow >= depth {
				return nil, 0, 0, newError(ErrHeaderLayout,
					"Header %s on header row %d declares rowspan=%d, but the header block only has %d row(s)",
					quote(h.Content), r, h.EffectiveRowspan(), depth)
			}

			cells = append(cells, cell)
			if err := claim(occupied, cells, len(cells)-1, r); err != nil {
				return nil, 0, 0, err
			}

			col = cell.LastCol + 1
		}
	}

	if len(occupied) == 0 {
		return nil, depth, 0, nil
	}

	for pos := range occupied {
		width = max(width, pos.col+1)
	}

	if err := checkHoles(occupied, depth, width); err != nil {
		return nil, 0, 0, err
	}

	return cells, depth, width, nil
}

// hasPos reports whether the grid position (row, col) is already claimed.
func hasPos(occupied map[gridPos]int, row, col int) bool {
	_, ok := occupied[gridPos{row, col}]

	return ok
}

// claim marks every grid position covered by cells[idx] as occupied, failing when one is already taken. startRow is
// the header row the cell was declared on, used in the error message.
func claim(occupied map[gridPos]int, cells []HeaderCell, idx, startRow int) error {
	cell := cells[idx]

	for r := cell.FirstRow; r <= cell.LastRow; r++ {
		for c := cell.FirstCol; c <= cell.LastCol; c++ {
			if prev, taken := occupied[gridPos{r, c}]; taken {
				return newError(ErrHeaderLayout, "Header %s on header row %d overlaps %s at cell (%d, %d)",
					quote(cell.Header.Content), startRow, quote(cells[prev].Header.Content), r, c)
			}

			occupied[gridPos{r, c}] = idx
		}
	}

	return nil
}

// checkHoles verifies that every position of the depth x width grid is covered.
func checkHoles(occupied map[gridPos]int, depth, width int) error {
	for r := range depth {
		for c := range width {
			if _, ok := occupied[gridPos{r, c}]; !ok {
				return newError(ErrHeaderLayout,
					"Header grid leaves a hole at row %d, column %d; every cell of the header block must be covered exactly once",
					r, c)
			}
		}
	}

	return nil
}

// LeafHeaders returns the bottom-most header covering each column, one entry per column, left to right.
//
// A leaf spanning several columns is repeated once per column it covers, so the result always lines up with
// ReportRow.Content. cells, depth and width are the values returned by LayoutHeaderGrid.
func LeafHeaders(cells []HeaderCell, depth, width int) []ReportHeader {
	leaves := make([]ReportHeader, width)
	set := make([]bool, width)

	for _, cell := range cells {
		if cell.LastRow != depth-1 {
			continue
		}

		for c := cell.FirstCol; c <= cell.LastCol; c++ {
			leaves[c] = cell.Header
			set[c] = true
		}
	}

	out := make([]ReportHeader, 0, width)
	for c, h := range leaves {
		if set[c] {
			out = append(out, h)
		}
	}

	return out
}
