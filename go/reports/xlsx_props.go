package reports

import (
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

// XLSXAuthor is the author and last editor recorded in the document properties of every workbook, the same value the
// Python engine writes.
const XLSXAuthor = "Layrz"

// Application properties the Python engine gets from xlsxwriter, which cannot change them; Write writes the same so a
// workbook does not reveal which engine produced it.
const (
	xlsxApplication = "Microsoft Excel"
	xlsxAppVersion  = "12.0000"
)

// xlsxPropsTime is the W3CDTF layout, in UTC and to the second, of the created and modified properties.
const xlsxPropsTime = "2006-01-02T15:04:05Z"

// setXlsxProperties replaces the excelize placeholder metadata (creator "xuri", a fixed 2006 date and the
// "Go Excelize" application) with the metadata the Python engine writes: the report name as the title, XLSXAuthor as
// the author and last editor, the export instant as the creation and modification time, and Microsoft Excel 12 as
// the application.
func setXlsxProperties(f *excelize.File, title string, now time.Time) error {
	stamp := now.UTC().Format(xlsxPropsTime)
	if err := f.SetDocProps(&excelize.DocProperties{
		Title:          title,
		Creator:        XLSXAuthor,
		LastModifiedBy: XLSXAuthor,
		Created:        stamp,
		Modified:       stamp,
	}); err != nil {
		return fmt.Errorf("set document properties: %w", err)
	}

	app := &excelize.AppProperties{Application: xlsxApplication, AppVersion: xlsxAppVersion}
	if err := f.SetAppProps(app); err != nil {
		return fmt.Errorf("set application properties: %w", err)
	}

	return nil
}
