package reports

// Page is a page of a Report. The implementations are *ReportPage, which holds tabular data, and the custom page
// type that builds its sheet with a callback. The interface is sealed: it cannot be implemented outside this package.
type Page interface {
	// PageName returns the page name, which becomes the sheet name.
	PageName() string

	reportPage()
}

// ReportPage is a page of tabular data: a header block and a list of rows.
//
// Headers is a flat header row. HeaderRows is a multi-row (grouped) header definition, top to bottom, where each
// header uses Colspan and Rowspan to build groups; it takes precedence over Headers when non-empty, and Validate then
// turns Headers into a read-only mirror of the bottom-most header of each column.
type ReportPage struct {
	// Name is the name of the page. Its length should be less than 60 characters, which is not enforced.
	Name string `json:"name"`
	// Headers is the flat list of report headers, one per column.
	Headers []ReportHeader `json:"headers"`
	// HeaderRows is the grouped header definition, top to bottom.
	HeaderRows [][]ReportHeader `json:"header_rows"`
	// Rows is the list of data rows.
	Rows []ReportRow `json:"rows"`
	// FreezeHeader freezes the whole header block.
	FreezeHeader bool `json:"freeze_header"`
}

// reportPage seals the Page interface.
func (*ReportPage) reportPage() {}

// PageName returns the name of the page.
func (p *ReportPage) PageName() string { return p.Name }

// ResolvedHeaderRows returns the header definition as rows, top to bottom. A page with a flat header resolves to a
// single row holding Headers, and a page without headers to no rows.
func (p *ReportPage) ResolvedHeaderRows() [][]ReportHeader {
	if len(p.HeaderRows) > 0 {
		return p.HeaderRows
	}

	if len(p.Headers) > 0 {
		return [][]ReportHeader{p.Headers}
	}

	return [][]ReportHeader{}
}

// HeaderDepth returns the number of sheet rows the header block occupies, 0 when the page declares no headers.
func (p *ReportPage) HeaderDepth() int {
	return len(p.ResolvedHeaderRows())
}

// ColumnCount returns the number of columns the page declares, which is the length of Headers. For a page that
// only sets HeaderRows this is 0 until Validate has derived Headers.
func (p *ReportPage) ColumnCount() int {
	return len(p.Headers)
}

// Validate checks the header grid and mirrors its bottom row into Headers. It returns the first problem found:
//
//   - a negative span (an error wrapping ErrInvalidSpan);
//   - an overlap, a hole or a rowspan that overflows the header block (ErrHeaderLayout), which also applies to a
//     flat Headers list that declares a rowspan above 1;
//   - Headers and HeaderRows that both are set and disagree on the column count (ErrHeaderMismatch).
//
// When HeaderRows is set and Headers is empty, Headers is filled with the bottom-most header of each column, so a
// validated page serialises with both. Validate is idempotent.
func (p *ReportPage) Validate() error {
	for _, h := range p.Headers {
		if err := h.checkSpans(); err != nil {
			return err
		}
	}

	for _, row := range p.HeaderRows {
		for _, h := range row {
			if err := h.checkSpans(); err != nil {
				return err
			}
		}
	}

	cells, depth, width, err := LayoutHeaderGrid(p.ResolvedHeaderRows())
	if err != nil {
		return err
	}

	if len(p.HeaderRows) == 0 {
		return nil
	}

	if len(p.Headers) > 0 && len(p.Headers) != width {
		return newError(ErrHeaderMismatch,
			"`headers` declares %d column(s) but `header_rows` resolves to %d; pass only `header_rows`, or make both agree",
			len(p.Headers), width)
	}

	if len(p.Headers) == 0 {
		p.Headers = LeafHeaders(cells, depth, width)
	}

	return nil
}

// NewReportPageFromHeaderMatrix builds a validated page from a column-major header matrix of shape (columns, levels).
//
// Each entry of headers is one column's label stack, top to bottom. Entries may be ReportHeader or *ReportHeader
// values or raw content. Neighbouring labels merge into a shared group only when every label above them merges too:
//
//	NewReportPageFromHeaderMatrix("Trips", [][]any{{"Asset"}, {"Speed", "Max"}, {"Speed", "Avg"}}, rows, false)
//
// The returned page has HeaderRows resolved from the matrix and Headers derived from it. It fails when a column
// declares no headers or the matrix cannot be tiled. The rows slice is copied.
func NewReportPageFromHeaderMatrix(
	name string, headers [][]any, rows []ReportRow, freezeHeader bool,
) (*ReportPage, error) {
	headerRows, err := CollapseHeaderMatrix(headers)
	if err != nil {
		return nil, err
	}

	p := &ReportPage{
		Name:         name,
		Headers:      []ReportHeader{},
		HeaderRows:   headerRows,
		Rows:         append([]ReportRow{}, rows...),
		FreezeHeader: freezeHeader,
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}

	return p, nil
}
