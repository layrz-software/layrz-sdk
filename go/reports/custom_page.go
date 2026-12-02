package reports

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ErrMissingBuilder is wrapped by the error Report.Write and Report.Export return for a CustomReportPage that has no
// Builder.
var ErrMissingBuilder = errors.New("reports: custom report page must have a builder")

// CustomReportPage is a page whose sheet is built by a callback instead of from tabular data. It is the Go
// counterpart of the Python CustomReportPage.
//
// The callback receives the workbook and the name of the sheet that was created for the page, and writes to it with
// the excelize API. After it returns, the width of every used column is fitted to its content with the rule of
// xlsxwriter's autofit; the content of a merged range counts toward its first column only. A custom page has no JSON
// form: the JSON export skips it.
type CustomReportPage struct {
	// Name is the name of the page, which becomes the sheet name after it is sanitised and made unique.
	Name string
	// Builder builds the sheet. It is required: a page without one makes the export fail with ErrMissingBuilder. An
	// error it returns aborts the export.
	Builder func(f *excelize.File, sheet string) error
}

// reportPage seals the Page interface.
func (*CustomReportPage) reportPage() {}

// PageName returns the name of the page.
func (p *CustomReportPage) PageName() string { return p.Name }

// MarshalJSON implements json.Marshaler. Only the name is emitted, because a callback has no JSON form.
func (p *CustomReportPage) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Name string `json:"name"`
	}{Name: p.Name})
}

// build runs the builder on sheet and then fits the column widths to the content the builder wrote.
func (p *CustomReportPage) build(f *excelize.File, sheet string) error {
	if p.Builder == nil {
		return fmt.Errorf("custom page %q: %w", p.Name, ErrMissingBuilder)
	}

	if err := p.Builder(f, sheet); err != nil {
		return fmt.Errorf("custom page %q: builder: %w", p.Name, err)
	}

	return p.fit(f, sheet)
}

// fit records the used range of the sheet, which excelize does not do for cells written through its API, and sets
// the width of every used column from its content, by the rule of xlsxwriter's autofit: see cellPixelWidth and
// columnWidth. The content of a merged range counts toward its top-left column only.
func (p *CustomReportPage) fit(f *excelize.File, sheet string) error {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return fmt.Errorf("custom page %q: read used range: %w", p.Name, err)
	}

	cols := 0
	for _, row := range rows {
		cols = max(cols, len(row))
	}

	if cols == 0 {
		return nil
	}

	last, err := excelize.ColumnNumberToName(cols)
	if err != nil {
		return fmt.Errorf("custom page %q: %w", p.Name, err)
	}

	if err := f.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", last, len(rows))); err != nil {
		return fmt.Errorf("custom page %q: set dimension: %w", p.Name, err)
	}

	skip, err := mergedSkips(f, sheet)
	if err != nil {
		return fmt.Errorf("custom page %q: %w", p.Name, err)
	}

	widest := make([]int, cols+1)

	for r, row := range rows {
		for c, v := range row {
			if v == "" || skip[[2]int{c + 1, r + 1}] {
				continue
			}

			axis, err := excelize.CoordinatesToCellName(c+1, r+1)
			if err != nil {
				return fmt.Errorf("custom page %q: %w", p.Name, err)
			}

			w, err := cellPixelWidth(f, sheet, axis)
			if err != nil {
				return fmt.Errorf("custom page %q: %w", p.Name, err)
			}

			widest[c+1] = max(widest[c+1], w)
		}
	}

	for c := 1; c <= cols; c++ {
		width, ok := columnWidth(widest[c])
		if !ok {
			continue
		}

		name, err := excelize.ColumnNumberToName(c)
		if err != nil {
			return fmt.Errorf("custom page %q: %w", p.Name, err)
		}

		if err := f.SetColWidth(sheet, name, name, width); err != nil {
			return fmt.Errorf("custom page %q: set column width: %w", p.Name, err)
		}
	}

	return nil
}
