package reports

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/pyconv"
	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/strftime"
)

// cellCol returns a default cell of the given type holding content.
func cellCol(dt ReportDataType, content any) ReportCol {
	c := NewReportCol(content)
	c.DataType = dt

	return c
}

// cellWant is the expectation of one convertDataCell case.
type cellWant struct {
	kind      valueKind
	text      string
	number    float64
	formula   string
	numFmt    string
	widthText string
	fallback  string
}

func TestConvertDataCell(t *testing.T) {
	t.Parallel()

	utc2 := time.FixedZone("", 2*3600)
	dt := time.Date(2024, 3, 9, 7, 5, 4, 123456000, utc2)
	currencyFmt := `"$" * #,##0.00;[Red]"$" * #,##0.00`

	tests := []struct {
		name string
		col  ReportCol
		want cellWant
	}{
		// BOOL: Python truthiness.
		{"bool zero is No", cellCol(DataTypeBool, 0), cellWant{kind: valueString, text: "No", widthText: "No"}},
		{"bool empty string is No", cellCol(DataTypeBool, ""), cellWant{kind: valueString, text: "No", widthText: "No"}},
		{"bool nil is No", cellCol(DataTypeBool, nil), cellWant{kind: valueString, text: "No", widthText: "No"}},
		{"bool json zero is No", cellCol(DataTypeBool, json.Number("0")), cellWant{kind: valueString, text: "No", widthText: "No"}},
		{"bool the string false is Yes", cellCol(DataTypeBool, "false"), cellWant{kind: valueString, text: "Yes", widthText: "Yes"}},
		{"bool one is Yes", cellCol(DataTypeBool, 1), cellWant{kind: valueString, text: "Yes", widthText: "Yes"}},

		// DATETIME: the string in the datetime's own zone.
		{"datetime default format", cellCol(DataTypeDatetime, dt), cellWant{kind: valueString, text: "2024-03-09 07:05:04", widthText: "2024-03-09 07:05:04"}},
		{"datetime pointer", cellCol(DataTypeDatetime, &dt), cellWant{kind: valueString, text: "2024-03-09 07:05:04", widthText: "2024-03-09 07:05:04"}},
		{"datetime that looks like a formula", cellDatetimeFmt("=%Y"), cellWant{kind: valueFormula, formula: "2024", widthText: "=2024"}},

		// INT: int(content).
		{"int from a float truncates", cellCol(DataTypeInt, 1.9), cellWant{kind: valueNumber, number: 1, widthText: "1"}},
		{"int from a negative float truncates toward zero", cellCol(DataTypeInt, -1.9), cellWant{kind: valueNumber, number: -1, widthText: "-1"}},
		{"int from a string", cellCol(DataTypeInt, "7"), cellWant{kind: valueNumber, number: 7, widthText: "7"}},
		{"int from a padded signed string", cellCol(DataTypeInt, " +1_000 "), cellWant{kind: valueNumber, number: 1000, widthText: "1000"}},
		{"int from a bool", cellCol(DataTypeInt, true), cellWant{kind: valueNumber, number: 1, widthText: "1"}},
		{"int from json.Number", cellCol(DataTypeInt, json.Number("12")), cellWant{kind: valueNumber, number: 12, widthText: "12"}},
		{
			"int falls back to the raw string",
			cellCol(DataTypeInt, "1.5"),
			cellWant{kind: valueString, text: "1.5", widthText: "1.5", fallback: "Invalid int value: 1.5"},
		},
		{
			"int falls back for an unparsable string",
			cellCol(DataTypeInt, "abc"),
			cellWant{kind: valueString, text: "abc", widthText: "abc", fallback: "Invalid int value: abc"},
		},
		{
			"int fallback is classified like any raw value",
			cellCol(DataTypeInt, "=1+1"),
			cellWant{kind: valueFormula, formula: "1+1", widthText: "=1+1", fallback: "Invalid int value: =1+1"},
		},
		{
			"int outside int64 falls back to the raw number",
			cellCol(DataTypeInt, 1e30),
			cellWant{kind: valueNumber, number: 1e30, widthText: "1e+30", fallback: "Invalid int value: 1e+30"},
		},

		// FLOAT: float(content) with 0.00.
		{"float from an int", cellCol(DataTypeFloat, 3), cellWant{kind: valueNumber, number: 3, numFmt: "0.00", widthText: "3.0"}},
		{"float from an exponent string", cellCol(DataTypeFloat, "1e3"), cellWant{kind: valueNumber, number: 1000, numFmt: "0.00", widthText: "1000.0"}},
		{"float from a float", cellCol(DataTypeFloat, cellSum()), cellWant{kind: valueNumber, number: cellSum(), numFmt: "0.00", widthText: "0.30000000000000004"}},
		{"float from a bool", cellCol(DataTypeFloat, true), cellWant{kind: valueNumber, number: 1, numFmt: "0.00", widthText: "1.0"}},
		{
			"float falls back without the number format",
			cellCol(DataTypeFloat, "abc"),
			cellWant{kind: valueString, text: "abc", widthText: "abc", fallback: "Invalid float value: abc"},
		},

		// CURRENCY: float(content) with the symbol format and no fallback.
		{"currency", cellCurrencyCol(1234.5, "$"), cellWant{kind: valueNumber, number: 1234.5, numFmt: currencyFmt, widthText: "1234.5"}},
		{
			"currency without a symbol",
			cellCurrencyCol("2", ""),
			cellWant{kind: valueNumber, number: 2, numFmt: `"" * #,##0.00;[Red]"" * #,##0.00`, widthText: "2.0"},
		},

		// STR: str(content), then classified.
		{"str nil is None", cellCol(DataTypeStr, nil), cellWant{kind: valueString, text: "None", widthText: "None"}},
		{"str true", cellCol(DataTypeStr, true), cellWant{kind: valueString, text: "True", widthText: "True"}},
		{"str float sum", cellCol(DataTypeStr, cellSum()), cellWant{kind: valueString, text: "0.30000000000000004", widthText: "0.30000000000000004"}},
		{"str integral float", cellCol(DataTypeStr, 1.0), cellWant{kind: valueString, text: "1.0", widthText: "1.0"}},
		{"str large float", cellCol(DataTypeStr, 1e16), cellWant{kind: valueString, text: "1e+16", widthText: "1e+16"}},
		{"str small float", cellCol(DataTypeStr, 1e-05), cellWant{kind: valueString, text: "1e-05", widthText: "1e-05"}},
		{"str int", cellCol(DataTypeStr, 42), cellWant{kind: valueString, text: "42", widthText: "42"}},
		{"str empty is blank", cellCol(DataTypeStr, ""), cellWant{kind: valueBlank, widthText: ""}},
		{"str formula", cellCol(DataTypeStr, "=1+1"), cellWant{kind: valueFormula, formula: "1+1", widthText: "=1+1"}},
		{"str array formula", cellCol(DataTypeStr, "{=SUM(A1:A2)}"), cellWant{kind: valueFormula, formula: "SUM(A1:A2)", widthText: "{=SUM(A1:A2)}"}},
		{"str url", cellCol(DataTypeStr, "ftp://f.org"), cellWant{kind: valueURL, text: "ftp://f.org", widthText: "ftp://f.org"}},
		{"unset data type is STR", ReportCol{Content: 5}, cellWant{kind: valueString, text: "5", widthText: "5"}},
		{"unknown data type is STR", cellCol(ReportDataType("weird"), 5), cellWant{kind: valueString, text: "5", widthText: "5"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, msg, err := convertDataCell(tc.col)
			if err != nil {
				t.Fatalf("convertDataCell error: %v", err)
			}

			cellCheck(t, got, msg, tc.want)
		})
	}
}

// cellSum returns 0.1 + 0.2 as a float64 value (a Go constant expression would be evaluated exactly).
func cellSum() float64 {
	a, b := 0.1, 0.2

	return a + b
}

// cellDatetimeFmt returns a DATETIME cell for 2024-03-09 with the given pattern.
func cellDatetimeFmt(pattern string) ReportCol {
	c := cellCol(DataTypeDatetime, time.Date(2024, 3, 9, 7, 5, 4, 0, time.UTC))
	c.DatetimeFormat = pattern

	return c
}

// cellCurrencyCol returns a CURRENCY cell.
func cellCurrencyCol(content any, symbol string) ReportCol {
	c := cellCol(DataTypeCurrency, content)
	c.CurrencySymbol = symbol

	return c
}

// cellCheck compares a converted cell with its expectation.
func cellCheck(t *testing.T, got cellValue, msg string, want cellWant) {
	t.Helper()

	if got.kind != want.kind {
		t.Fatalf("kind = %d, want %d (value %+v)", got.kind, want.kind, got)
	}

	if got.text != want.text || got.number != want.number || got.formula.Text != want.formula {
		t.Errorf("value = text %q number %v formula %q, want text %q number %v formula %q",
			got.text, got.number, got.formula.Text, want.text, want.number, want.formula)
	}

	if got.numFmt != want.numFmt {
		t.Errorf("numFmt = %q, want %q", got.numFmt, want.numFmt)
	}

	if got.widthText != want.widthText {
		t.Errorf("widthText = %q, want %q", got.widthText, want.widthText)
	}

	if msg != want.fallback {
		t.Errorf("fallbackMsg = %q, want %q", msg, want.fallback)
	}
}

func TestConvertDataCellErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		col  ReportCol
		is   error
	}{
		{"datetime with a string", cellCol(DataTypeDatetime, "2024-01-01"), nil},
		{"datetime with nil", cellCol(DataTypeDatetime, nil), nil},
		{"datetime with a nil pointer", cellCol(DataTypeDatetime, (*time.Time)(nil)), nil},
		{"datetime with a number", cellCol(DataTypeDatetime, 5), nil},
		{"datetime with an unsupported directive", cellDatetimeFmt("%s"), strftime.ErrUnsupportedDirective},
		{"datetime with a trailing percent", cellDatetimeFmt("100%"), strftime.ErrUnsupportedDirective},
		{"int with nil", cellCol(DataTypeInt, nil), pyconv.ErrType},
		{"int with a time", cellCol(DataTypeInt, time.Now()), pyconv.ErrType},
		{"int with a slice", cellCol(DataTypeInt, []int{1}), pyconv.ErrType},
		{"int with +Inf (OverflowError)", cellCol(DataTypeInt, math.Inf(1)), pyconv.ErrType},
		{"int with NaN falls back to a non-finite raw number", cellCol(DataTypeInt, math.NaN()), nil},
		{"int with -Inf (OverflowError)", cellCol(DataTypeInt, math.Inf(-1)), pyconv.ErrType},
		{"float with nil", cellCol(DataTypeFloat, nil), pyconv.ErrType},
		{"float with NaN", cellCol(DataTypeFloat, math.NaN()), nil},
		{"float with +Inf", cellCol(DataTypeFloat, math.Inf(1)), nil},
		{"float with the string inf", cellCol(DataTypeFloat, "inf"), nil},
		{"float with the string nan", cellCol(DataTypeFloat, "NaN"), nil},
		{"currency with an invalid string has no fallback", cellCurrencyCol("x", "$"), pyconv.ErrValue},
		{"currency with nil", cellCurrencyCol(nil, "$"), pyconv.ErrType},
		{"currency with +Inf", cellCurrencyCol(math.Inf(1), "$"), nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := convertDataCell(tc.col)
			if err == nil {
				t.Fatal("convertDataCell returned no error")
			}

			if !errors.Is(err, ErrCellConversion) {
				t.Errorf("error %v does not wrap ErrCellConversion", err)
			}

			if tc.is != nil && !errors.Is(err, tc.is) {
				t.Errorf("error %v does not wrap %v", err, tc.is)
			}
		})
	}
}

func TestConvertDataCellEffectiveDefaults(t *testing.T) {
	t.Parallel()

	// A zero DatetimeFormat means the default pattern.
	c := ReportCol{Content: time.Date(2024, 3, 9, 7, 5, 4, 0, time.UTC), DataType: DataTypeDatetime}

	got, _, err := convertDataCell(c)
	if err != nil || got.text != "2024-03-09 07:05:04" {
		t.Errorf("got %+v, %v; want the default format", got, err)
	}
}

func TestConvertDataCellEveryDirective(t *testing.T) {
	t.Parallel()

	// Expected value produced by CPython for the same datetime and pattern.
	c := cellDatetimeFmt("%Y %m %d %H %M %S %y %b %B %a %A %p %I %f %z %Z %j %%")
	c.Content = time.Date(2024, 3, 9, 7, 5, 4, 123456000, time.FixedZone("", 2*3600))

	got, _, err := convertDataCell(c)
	if err != nil {
		t.Fatal(err)
	}

	const want = "2024 03 09 07 05 04 24 Mar March Sat Saturday AM 07 123456 +0200 UTC+02:00 069 %"
	if got.text != want {
		t.Errorf("text = %q, want %q", got.text, want)
	}
}
