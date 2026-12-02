package reports

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/pyconv"
	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/strftime"
	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// ErrCellConversion is wrapped by every error returned when a cell or header content cannot be turned into a
// worksheet value: content of a type the Python exporter would crash on, a non-finite number, a DATETIME cell that
// does not hold a time, a strftime pattern with an unsupported directive, or a link that xlsxwriter rejects.
var ErrCellConversion = errors.New("reports: cell conversion failed")

// valueKind is the way a converted value is written to the worksheet.
type valueKind int

const (
	// valueBlank is a formatted cell without content.
	valueBlank valueKind = iota
	// valueString is a plain string cell.
	valueString
	// valueNumber is a numeric cell.
	valueNumber
	// valueBool is a boolean cell.
	valueBool
	// valueFormula is a formula cell.
	valueFormula
	// valueURL is a string cell that carries a hyperlink.
	valueURL
	// valueEmpty is a cell that is left completely untouched (no value and no format). Its text field carries the
	// warning that explains why.
	valueEmpty
)

// cellValue is a report cell converted to the typed value xlsxwriter would have written, ready for writeCellValue.
//
// Only the fields of the active kind are meaningful, with one exception: numFmt and widthText are always valid.
type cellValue struct {
	// kind selects the active field.
	kind valueKind
	// text is the string of a valueString, the display text of a valueURL and the warning of a valueEmpty.
	text string
	// number is the value of a valueNumber.
	number float64
	// boolean is the value of a valueBool.
	boolean bool
	// formula is the prepared formula of a valueFormula.
	formula xlsxcompat.Formula
	// url is the parsed link of a valueURL.
	url xlsxcompat.URL
	// numFmt is the number format the cell must be styled with, or empty for General.
	numFmt string
	// widthText is the text the column-width calculation measures: Python's str(value) of the converted value. It is
	// set for every kind, including valueEmpty, because an ignored URL still widens its column.
	widthText string
}

// convertDataCell converts the content of a data cell the way the Python exporter does for its data type.
//
// A non-empty fallbackMsg means Python caught a ValueError and wrote the raw content instead (INT and FLOAT cells
// only); the caller turns it into a warning that names the cell. An error means Python would have crashed, or that the
// value cannot be represented in a worksheet; it wraps ErrCellConversion.
//
// Like Python, every string produced here (including "Yes", "No" and formatted dates) is written through the
// type-dispatching writer, so a string that starts with "=" becomes a formula and a URL-like string becomes a
// hyperlink. This is documented, user-approved behaviour.
func convertDataCell(col ReportCol) (v cellValue, fallbackMsg string, err error) {
	switch col.EffectiveDataType() {
	case DataTypeBool:
		v, err = cellBool(col)
	case DataTypeDatetime:
		v, err = cellDatetime(col)
	case DataTypeInt:
		return cellInt(col)
	case DataTypeFloat:
		return cellFloat(col)
	case DataTypeCurrency:
		v, err = cellCurrency(col)
	default:
		v, err = tokenFromString(pyconv.Str(col.Content))
	}

	return v, "", err
}

// cellBool converts a BOOL cell: Python truthiness rendered as "Yes" or "No".
func cellBool(col ReportCol) (cellValue, error) {
	if pyconv.Truthy(col.Content) {
		return tokenFromString("Yes")
	}

	return tokenFromString("No")
}

// cellDatetime converts a DATETIME cell: content.strftime(datetime_format), in the datetime's own zone.
func cellDatetime(col ReportCol) (cellValue, error) {
	t, ok := cellTime(col.Content)
	if !ok {
		return cellValue{}, fmt.Errorf("%w: DATETIME cell needs a time.Time, got %T", ErrCellConversion, col.Content)
	}

	s, err := strftime.Format(t, col.EffectiveDatetimeFormat())
	if err != nil {
		return cellValue{}, fmt.Errorf("%w: DATETIME cell: %w", ErrCellConversion, err)
	}

	return tokenFromString(s)
}

// cellInt converts an INT cell: int(content), truncating floats. A pyconv.ErrValue falls back to the raw content.
func cellInt(col ReportCol) (cellValue, string, error) {
	i, err := pyconv.Int(col.Content)
	switch {
	case errors.Is(err, pyconv.ErrValue):
		return cellFallback(col, "int")
	case err != nil:
		return cellValue{}, "", fmt.Errorf("%w: INT cell: %w", ErrCellConversion, err)
	}

	return cellValue{kind: valueNumber, number: float64(i), widthText: strconv.FormatInt(i, 10)}, "", nil
}

// cellFloat converts a FLOAT cell: float(content) with the "0.00" format. A pyconv.ErrValue falls back to the raw
// content, which keeps the General format.
func cellFloat(col ReportCol) (cellValue, string, error) {
	f, err := pyconv.Float(col.Content)
	switch {
	case errors.Is(err, pyconv.ErrValue):
		return cellFallback(col, "float")
	case err != nil:
		return cellValue{}, "", fmt.Errorf("%w: FLOAT cell: %w", ErrCellConversion, err)
	}

	v, err := cellNumber(f, pyconv.FormatFloat(f))
	if err != nil {
		return cellValue{}, "", fmt.Errorf("FLOAT cell: %w", err)
	}

	v.numFmt = "0.00"
	return v, "", nil
}

// cellCurrency converts a CURRENCY cell: float(content) with the currency format. Python has no try/except here, so
// an invalid value is an error and never a fallback.
func cellCurrency(col ReportCol) (cellValue, error) {
	f, err := pyconv.Float(col.Content)
	if err != nil {
		return cellValue{}, fmt.Errorf("%w: CURRENCY cell: %w", ErrCellConversion, err)
	}

	v, err := cellNumber(f, pyconv.FormatFloat(f))
	if err != nil {
		return cellValue{}, fmt.Errorf("CURRENCY cell: %w", err)
	}

	sym := col.CurrencySymbol
	v.numFmt = fmt.Sprintf(`"%s" * #,##0.00;[Red]"%s" * #,##0.00`, sym, sym)
	return v, nil
}

// cellFallback reproduces Python's except-ValueError branch: the raw content is written instead, and the message that
// Python logs is returned for the caller to report.
func cellFallback(col ReportCol, kind string) (cellValue, string, error) {
	v, err := convertRawToken(col.Content)
	if err != nil {
		return cellValue{}, "", err
	}

	return v, fmt.Sprintf("Invalid %s value: %s", kind, pyconv.Str(col.Content)), nil
}

// cellNumber builds a numeric value, rejecting NaN and the infinities like xlsxwriter's write_number does.
func cellNumber(f float64, widthText string) (cellValue, error) {
	if !cellFinite(f) {
		return cellValue{}, fmt.Errorf("%w: %s is not a finite number", ErrCellConversion, widthText)
	}

	return cellValue{kind: valueNumber, number: f, widthText: widthText}, nil
}

// cellTime extracts a time from DATETIME content. Only time.Time and a non-nil *time.Time qualify.
func cellTime(content any) (time.Time, bool) {
	switch x := content.(type) {
	case time.Time:
		return x, true
	case *time.Time:
		if x != nil {
			return *x, true
		}
	}

	return time.Time{}, false
}

// writeCellValue writes v to axis of sheet and styles the cell with styleID.
//
// A valueEmpty writes nothing at all, not even the style, and returns v.text as the warning. A valueURL whose sheet
// already holds the maximum number of hyperlinks is dropped the same way, with a warning. A dynamic-array formula is
// written as a plain array formula, because excelize cannot write the dynamic-array cell metadata; the returned
// warning says so. A formula token that is only "=" is written as an empty cell, because excelize deletes an empty
// formula (Python writes an empty formula element). A formula is written without a cached result, where xlsxwriter
// stores 0; the workbook is flagged for full recalculation on load, so only a viewer that does not recalculate sees
// a difference. Strings over 32,767 UTF-16 units are truncated silently, as xlsxwriter does.
func writeCellValue(f *excelize.File, sheet, axis string, v cellValue, styleID int) (warning string, err error) {
	switch v.kind {
	case valueEmpty:
		return v.text, nil
	case valueBlank:
	case valueString:
		err = f.SetCellStr(sheet, axis, cellTruncate(v.text))
	case valueNumber:
		err = cellWriteNumber(f, sheet, axis, v.number)
	case valueBool:
		err = f.SetCellBool(sheet, axis, v.boolean)
	case valueFormula:
		warning, err = cellWriteFormula(f, sheet, axis, v.formula)
	case valueURL:
		var written bool
		if written, err = cellWriteURL(f, sheet, axis, v); err == nil && !written {
			return "ignoring URL: the worksheet already holds the maximum number of hyperlinks", nil
		}
	default:
		err = fmt.Errorf("%w: unknown value kind %d", ErrCellConversion, v.kind)
	}

	if err == nil {
		err = f.SetCellStyle(sheet, axis, axis, styleID)
	}

	if err != nil {
		return "", fmt.Errorf("write cell %s!%s: %w", sheet, axis, err)
	}

	return warning, nil
}

// cellTruncate cuts s to the 32,767 UTF-16 units a cell can hold.
func cellTruncate(s string) string {
	out, _ := xlsxcompat.TruncateString(s)
	return out
}

// cellWriteNumber writes f as an unformatted numeric cell with xlsxwriter's "%.16G" digits. excelize's own number
// setters keep only 15 significant digits, which would corrupt 16-digit integers, so the text is written verbatim.
func cellWriteNumber(file *excelize.File, sheet, axis string, f float64) error {
	if !cellFinite(f) {
		return fmt.Errorf("%w: %v is not a finite number", ErrCellConversion, f)
	}

	return file.SetCellDefault(sheet, axis, strconv.FormatFloat(f, 'G', 16, 64))
}

// cellWriteFormula writes a formula cell. Array formulas cover the cell itself, like xlsxwriter's single-cell array
// formula. The returned warning is set for dynamic-array formulas.
func cellWriteFormula(f *excelize.File, sheet, axis string, fm xlsxcompat.Formula) (string, error) {
	if !fm.Array {
		return "", f.SetCellFormula(sheet, axis, fm.Text)
	}

	kind := excelize.STCellFormulaTypeArray
	err := f.SetCellFormula(sheet, axis, fm.Text, excelize.FormulaOpts{Type: &kind, Ref: &axis})
	if err != nil || !fm.Dynamic {
		return "", err
	}

	return "dynamic array formula written as a plain array formula (excelize cannot write dynamic-array metadata)", nil
}

// cellWriteURL writes the hyperlink and then its display string. written is false when excelize refuses the link
// because the sheet holds too many hyperlinks, in which case the cell is left untouched.
func cellWriteURL(f *excelize.File, sheet, axis string, v cellValue) (written bool, err error) {
	linkType, target := "External", v.url.Target
	if v.url.Type == xlsxcompat.LinkLocation {
		linkType = "Location"
	} else if v.url.Anchor != "" {
		// excelize has no location attribute for external links, so the anchor travels in the target.
		target += "#" + v.url.Anchor
	}

	err = f.SetCellHyperLink(sheet, axis, target, linkType)
	if errors.Is(err, excelize.ErrTotalSheetHyperlinks) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, f.SetCellStr(sheet, axis, cellTruncate(v.text))
}
