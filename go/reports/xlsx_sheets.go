package reports

import (
	"errors"
	"fmt"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// ErrSheetNameCollision is wrapped by the error returned when two pages get sheet names that the shared naming rule
// keeps apart but excelize treats as the same sheet, because it folds case differently (for example the Greek final
// sigma and the plain one). Python has no such case; there the two pages would get two sheets.
var ErrSheetNameCollision = errors.New("reports: sheet names collide in the spreadsheet library")

// errNilPage is wrapped by the error returned for a nil entry in Report.Pages.
var errNilPage = errors.New("reports: nil page")

// xlsxPage is one page of a report, ready to render: either a validated copy of a ReportPage or a custom page.
type xlsxPage struct {
	// name is the page name.
	name string
	// data is the validated copy of the page, nil for a custom page.
	data *ReportPage
	// custom is the custom page, nil for a data page.
	custom *CustomReportPage
}

// xlsxPrepare checks every page and returns them in order. A *ReportPage is validated on a copy, because Validate
// mutates the page and the caller's report must stay untouched; the copy shares the slices but Validate only replaces
// the Headers slice, never an element. A custom page without a builder is rejected here, before anything is rendered.
func xlsxPrepare(pages []Page) ([]xlsxPage, error) {
	out := make([]xlsxPage, 0, len(pages))

	for i, page := range pages {
		switch p := page.(type) {
		case *ReportPage:
			if p == nil {
				return nil, fmt.Errorf("page %d: %w", i, errNilPage)
			}

			cp := *p
			if err := cp.Validate(); err != nil {
				return nil, fmt.Errorf("page %q: %w", p.Name, err)
			}

			out = append(out, xlsxPage{name: p.Name, data: &cp})
		case *CustomReportPage:
			if p == nil {
				return nil, fmt.Errorf("page %d: %w", i, errNilPage)
			}

			if p.Builder == nil {
				return nil, fmt.Errorf("custom page %q: %w", p.Name, ErrMissingBuilder)
			}

			out = append(out, xlsxPage{name: p.Name, custom: p})
		default:
			return nil, fmt.Errorf("page %d: %w", i, errNilPage)
		}
	}

	return out, nil
}

// xlsxCreateSheets creates one sheet per page and returns their names. The names follow the shared Go and Python
// rule of xlsxcompat.SheetNames: sanitised, at most 31 UTF-16 units and unique ignoring case. The default sheet that
// excelize creates is renamed for the first page, and kept as it is when the report has no pages, like xlsxwriter.
//
// excelize silently reuses an existing sheet when asked to create one whose name only differs in case, using its own
// case folding, which is not the one of the shared rule (for example the two Greek sigmas). That would merge two
// pages into one sheet, so it is detected and reported as an error.
func xlsxCreateSheets(f *excelize.File, pages []xlsxPage) ([]string, error) {
	titles := make([]string, len(pages))
	for i, p := range pages {
		titles[i] = p.name
	}

	names := xlsxcompat.SheetNames(titles)
	if len(names) == 0 {
		return names, nil
	}

	if err := f.SetSheetName(f.GetSheetName(0), names[0]); err != nil {
		return nil, fmt.Errorf("name sheet %q: %w", names[0], err)
	}

	for i := 1; i < len(names); i++ {
		idx, err := f.NewSheet(names[i])
		if err != nil {
			return nil, fmt.Errorf("create sheet %q: %w", names[i], err)
		}

		if idx != i {
			return nil, fmt.Errorf("%w: %q is the same sheet as %q", ErrSheetNameCollision, names[i], f.GetSheetName(idx))
		}
	}

	return names, nil
}
