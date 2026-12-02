package reports

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// errJSONDatetimeContent is wrapped by the error ExportJSON returns for a DATETIME cell whose content is not a
// time.Time. Python fails the same way, with an AttributeError, when the content has no `timestamp` method.
var errJSONDatetimeContent = errors.New("reports: datetime cell content is not a time.Time")

// errJSONNilPage is wrapped by the error ExportJSON returns for a nil *ReportPage in Report.Pages.
var errJSONNilPage = errors.New("reports: nil report page")

// jsonTextBlack and jsonTextWhite are the text colours the JSON export computes from a background colour.
const (
	jsonTextBlack = "#000000"
	jsonTextWhite = "#ffffff"
)

// JSONReport is the JSON representation of a Report produced by Report.ExportJSON.
type JSONReport struct {
	// Name is the name of the report.
	Name string `json:"name"`
	// IsProtected is set to true, and only then, when a password was requested: the export refuses to expose the
	// content of a protected report, so Pages is empty.
	IsProtected *bool `json:"is_protected,omitempty"`
	// Pages are the exported pages, in report order. Custom pages are not exported.
	Pages []JSONPage `json:"pages"`
}

// JSONPage is the JSON representation of a ReportPage.
type JSONPage struct {
	// Name is the name of the page.
	Name string `json:"name"`
	// Headers are the leaf headers, one per column.
	Headers []JSONHeader `json:"headers"`
	// Rows are the data rows.
	Rows []JSONRow `json:"rows"`
	// HeaderRows is the grouped header definition, only present when the page declares one.
	HeaderRows [][]JSONHeaderRowCell `json:"header_rows,omitempty"`
}

// JSONHeader is a leaf header of a JSONPage.
type JSONHeader struct {
	// Content is the header content.
	Content any `json:"content"`
	// TextColor is "#000000" or "#ffffff", whichever contrasts with Color.
	TextColor string `json:"text_color"`
	// Color is the background colour.
	Color string `json:"color"`
}

// JSONHeaderRowCell is one header of the grouped header definition of a JSONPage.
type JSONHeaderRowCell struct {
	// Content is the header content.
	Content any `json:"content"`
	// TextColor is "#000000" or "#ffffff", whichever contrasts with Color.
	TextColor string `json:"text_color"`
	// Color is the background colour.
	Color string `json:"color"`
	// Colspan is the number of columns the header spans.
	Colspan int `json:"colspan"`
	// Rowspan is the number of header rows the header spans.
	Rowspan int `json:"rowspan"`
}

// JSONRow is a data row of a JSONPage.
type JSONRow struct {
	// Content holds the cells of the row, left to right.
	Content []JSONCell `json:"content"`
	// Compact marks the row as compact.
	Compact bool `json:"compact"`
}

// JSONCell is a data cell of a JSONRow.
type JSONCell struct {
	// Content is the cell content. A DATETIME cell holds its instant as Unix epoch seconds, as a float64.
	Content any `json:"content"`
	// TextColor is "#000000" or "#ffffff", whichever contrasts with Color.
	TextColor string `json:"text_color"`
	// Color is the background colour.
	Color string `json:"color"`
	// DataType is the upper-case name of the cell data type, for example "STR" or "DATETIME".
	DataType string `json:"data_type"`
}

// ExportJSON returns the JSON representation of the report.
//
// A non-empty password returns a stub with IsProtected set and no pages, like the Python exporter: the JSON format
// cannot be protected, so it refuses to expose the content instead. Otherwise every *ReportPage is validated (on a
// copy, so the report is never modified), its leaf headers are resolved from the header grid, the text colours are
// computed from the background colours and DATETIME cells become epoch seconds. Pages that are not a *ReportPage
// are skipped.
//
// It fails when a page does not validate, a colour is not a valid "#RRGGBB" or "#RRGGBBAA" hex string, or a DATETIME
// cell does not hold a time.Time.
func (r Report) ExportJSON(password string) (JSONReport, error) {
	if password != "" {
		protected := true

		return JSONReport{Name: r.Name, IsProtected: &protected, Pages: []JSONPage{}}, nil
	}

	out := JSONReport{Name: r.Name, Pages: make([]JSONPage, 0, len(r.Pages))}

	for i, p := range r.Pages {
		switch page := p.(type) {
		case *ReportPage:
			jp, err := jsonExportPage(page)
			if err != nil {
				return JSONReport{}, fmt.Errorf("report %q, page %d: %w", r.Name, i, err)
			}

			out.Pages = append(out.Pages, jp)
		default:
			// Pages without tabular data have no JSON form.
		}
	}

	return out, nil
}

// jsonExportPage converts one page. The page is validated on a copy, because Validate fills Headers.
func jsonExportPage(page *ReportPage) (JSONPage, error) {
	if page == nil {
		return JSONPage{}, errJSONNilPage
	}

	cp := *page
	if err := cp.Validate(); err != nil {
		return JSONPage{}, fmt.Errorf("page %q: %w", page.Name, err)
	}

	cells, depth, width, err := LayoutHeaderGrid(cp.ResolvedHeaderRows())
	if err != nil {
		return JSONPage{}, fmt.Errorf("page %q: %w", page.Name, err)
	}

	leaves := LeafHeaders(cells, depth, width)
	out := JSONPage{
		Name:    page.Name,
		Headers: make([]JSONHeader, 0, len(leaves)),
		Rows:    make([]JSONRow, 0, len(page.Rows)),
	}

	for c, h := range leaves {
		text, err := jsonTextColor(h.EffectiveColor())
		if err != nil {
			return JSONPage{}, fmt.Errorf("page %q, header %d: %w", page.Name, c, err)
		}

		out.Headers = append(out.Headers, JSONHeader{Content: h.Content, TextColor: text, Color: h.EffectiveColor()})
	}

	for r, row := range page.Rows {
		jr, err := jsonExportRow(row)
		if err != nil {
			return JSONPage{}, fmt.Errorf("page %q, row %d: %w", page.Name, r, err)
		}

		out.Rows = append(out.Rows, jr)
	}

	if len(page.HeaderRows) > 0 {
		out.HeaderRows, err = jsonExportHeaderRows(page.HeaderRows)
		if err != nil {
			return JSONPage{}, fmt.Errorf("page %q: %w", page.Name, err)
		}
	}

	return out, nil
}

// jsonExportHeaderRows converts the grouped header definition, keeping its row structure.
func jsonExportHeaderRows(rows [][]ReportHeader) ([][]JSONHeaderRowCell, error) {
	out := make([][]JSONHeaderRowCell, 0, len(rows))

	for r, row := range rows {
		jr := make([]JSONHeaderRowCell, 0, len(row))

		for c, h := range row {
			text, err := jsonTextColor(h.EffectiveColor())
			if err != nil {
				return nil, fmt.Errorf("header row %d, header %d: %w", r, c, err)
			}

			jr = append(jr, JSONHeaderRowCell{
				Content:   h.Content,
				TextColor: text,
				Color:     h.EffectiveColor(),
				Colspan:   h.EffectiveColspan(),
				Rowspan:   h.EffectiveRowspan(),
			})
		}

		out = append(out, jr)
	}

	return out, nil
}

// jsonExportRow converts one data row.
func jsonExportRow(row ReportRow) (JSONRow, error) {
	out := JSONRow{Content: make([]JSONCell, 0, len(row.Content)), Compact: row.Compact}

	for c, col := range row.Content {
		content := col.Content
		if col.EffectiveDataType() == DataTypeDatetime {
			secs, err := jsonEpochSeconds(col.Content)
			if err != nil {
				return JSONRow{}, fmt.Errorf("cell %d: %w", c, err)
			}

			content = secs
		}

		text, err := jsonTextColor(col.EffectiveColor())
		if err != nil {
			return JSONRow{}, fmt.Errorf("cell %d: %w", c, err)
		}

		out.Content = append(out.Content, JSONCell{
			Content:   content,
			TextColor: text,
			Color:     col.EffectiveColor(),
			DataType:  col.EffectiveDataType().Name(),
		})
	}

	return out, nil
}

// jsonTextColor returns the text colour that contrasts with the background colour, black or white.
func jsonTextColor(background string) (string, error) {
	black, err := xlsxcompat.UseBlack(background)
	if err != nil {
		return "", fmt.Errorf("color %q: %w", background, err)
	}

	if black {
		return jsonTextBlack, nil
	}

	return jsonTextWhite, nil
}

// jsonEpochSeconds converts a time.Time (or a non-nil *time.Time) to Unix epoch seconds the way Python's
// datetime.timestamp() does: the instant is truncated to whole microseconds and divided by 1e6 with a single
// correctly rounded division.
func jsonEpochSeconds(v any) (float64, error) {
	var t time.Time

	switch x := v.(type) {
	case time.Time:
		t = x
	case *time.Time:
		if x == nil {
			return 0, fmt.Errorf("%w: got a nil *time.Time", errJSONDatetimeContent)
		}

		t = *x
	default:
		return 0, fmt.Errorf("%w: got %T", errJSONDatetimeContent, v)
	}

	micros := t.Unix()*1_000_000 + int64(t.Nanosecond())/1_000
	secs, _ := new(big.Rat).SetFrac64(micros, 1_000_000).Float64()

	return secs, nil
}
