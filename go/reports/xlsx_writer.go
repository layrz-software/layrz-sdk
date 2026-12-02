package reports

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// Write renders the report as a Microsoft Excel (.xlsx) workbook and writes it to w with a single call to w.Write. It
// returns the warnings found on the way; a failed Write returns a zero Result and nothing is written to w. Sheet order
// equals page order.
//
// Everything is rendered in memory first: the password is checked and every page is validated (on copies, so the
// report is never modified) before any sheet is built, and the bytes only reach w once encryption has succeeded.
//
// # Pages
//
// A *ReportPage becomes a sheet with its header block, its rows and column widths estimated from the content. A
// *CustomReportPage is built by its callback and its columns are then fitted to the content; one without a Builder
// fails with ErrMissingBuilder. Sheet names are the page names, sanitised and made unique by the rule shared with the
// Python engine; a report without pages still produces one empty sheet named Sheet1.
//
// # Formulas and URLs
//
// For parity with xlsxwriter, text that starts with "=" (or is wrapped as "{=...}") is written as a formula, and text
// that starts with a link scheme (http://, https://, ftp://, ftps://, mailto:, internal:, external: or file://) is
// written as a hyperlink. This also applies to the strings the exporter produces itself, such as formatted dates. It
// is kept on purpose, by explicit decision, and it is a spreadsheet injection vector: text that comes from an
// untrusted source must be sanitised by the caller, for example by prefixing it with a space.
//
// # Warnings
//
// Problems that do not stop the export are returned in Result.Warnings and never logged: an INT or FLOAT cell whose
// content is not a number (the raw content is written instead), a dynamic-array formula written as a plain array
// formula, a link that is too long or beyond the 65,530 links a sheet can hold (the cell is left empty), headers that
// declare a different number of columns than the widest row, and a column wider than Excel allows.
//
// # Column widths
//
// Widths follow the Python estimate: 1.2 characters per character of data and 1.8 per character of a header, spread
// over the columns a merged header covers. Excel cannot hold a column wider than 255 characters. Python writes the
// estimate unchanged, which produces an invalid file, whereas Write clamps the width to 255 and returns a Warning.
//
// # Row outline
//
// A compact row is hidden and gets outline level 1, so it is grouped with its neighbours. Like the Python engine, a
// page that has at least one compact row also gets outlineLevelRow="1" on its sheetFormatPr and collapsed="1" on
// every data row that is not compact, which Excel needs to draw the outline gutter. excelize has no setter for either
// attribute, so Write adds them by patching the worksheet XML of the unencrypted workbook, before encryption; every
// other part of the file is left byte for byte as excelize wrote it. Pages without compact rows and custom pages are
// not touched. LibreOffice keeps the grouping of a patched workbook; Microsoft Excel itself was not tested on the
// build machine.
//
// # Deviations from Python
//
// This section covers what is specific to writing a workbook; the package documentation holds the complete list of
// deviations from the Python engine.
//
// Besides the column width clamp, Write fails with ErrSheetNameCollision where Python would succeed: two page names
// that the shared naming rule keeps apart but that excelize folds to the same sheet (such as the Greek final sigma
// and the plain one) cannot be written as two sheets.
//
// For a page with no compact rows Python still writes collapsed="1" on every data row, while Write leaves such sheets
// unpatched. The attribute has no effect without an outline, so the difference is not visible in a spreadsheet
// application. If the outline attributes cannot be added to a sheet that needs them, Write fails with an error
// wrapping ErrOutlinePatch; that signals a bug or an incompatible excelize version, never bad input.
//
// # Document properties
//
// Like the Python engine, the workbook records the report name as its title, XLSXAuthor as its author and last
// editor, the instant ExportOptions.Now returns (time.Now when nil) as its creation and modification time, in UTC, and
// Microsoft Excel 12 as its application, instead of the excelize defaults.
//
// # Password
//
// A non-empty ExportOptions.Password encrypts the workbook in memory with ECMA-376 Standard encryption (AES-128 with
// SHA-1). The Python engine writes Agile encryption (AES-256 with SHA-512); each engine opens the files of the other.
// A password over 255 UTF-16 code units fails with ErrPasswordTooLong before anything is rendered. The password is
// never logged.
func (r Report) Write(w io.Writer, opts ExportOptions) (Result, error) {
	data, res, err := r.render(opts)
	if err != nil {
		return Result{}, err
	}

	if _, err := w.Write(data); err != nil {
		return Result{}, fmt.Errorf("write workbook: %w", err)
	}

	return res, nil
}

// render builds the whole workbook in memory and returns its final bytes: encrypted when the options carry a
// password.
func (r Report) render(opts ExportOptions) ([]byte, Result, error) {
	if err := checkPassword(opts.Password); err != nil {
		return nil, Result{}, err
	}

	pages, err := xlsxPrepare(r.Pages)
	if err != nil {
		return nil, Result{}, err
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := setXlsxProperties(f, r.Name, opts.now()); err != nil {
		return nil, Result{}, err
	}

	book := &xlsxBook{file: f, styles: newXlsxStyles(f)}

	if err := book.build(pages); err != nil {
		return nil, Result{}, err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, Result{}, fmt.Errorf("build workbook: %w", err)
	}

	patched, err := patchOutline(buf.Bytes(), book.outline)
	if err != nil {
		return nil, Result{}, err
	}

	data, err := encryptWorkbook(patched, opts.Password)
	if err != nil {
		return nil, Result{}, err
	}

	return data, Result{Warnings: book.warnings}, nil
}

// build creates the sheets of the pages and renders every page on its sheet.
func (b *xlsxBook) build(pages []xlsxPage) error {
	fullCalc := true
	if err := b.file.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &fullCalc}); err != nil {
		return fmt.Errorf("set calculation properties: %w", err)
	}

	names, err := xlsxCreateSheets(b.file, pages)
	if err != nil {
		return err
	}

	for i, page := range pages {
		if page.custom != nil {
			err = page.custom.build(b.file, names[i])
		} else {
			err = b.writeReportPage(page.data, names[i])
		}

		if err != nil {
			return fmt.Errorf("page %q: %w", page.name, err)
		}
	}

	return nil
}
