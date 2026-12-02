package reports

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/pyconv"
	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// convertRawToken converts the content of a header (or any raw value) the way xlsxwriter's type-dispatching write()
// does, without the str() conversion that data cells go through:
//
//   - nil is a blank cell;
//   - bool is a boolean cell;
//   - integers, floats and json.Number are numeric cells (NaN and the infinities are an error);
//   - a string is classified by xlsxcompat.ClassifyString: empty is blank, "=..." and "{=...}" are formulas, a
//     recognised URL scheme is a hyperlink, anything else is a string;
//   - a time.Time is its Excel date serial (see tokenFromTime): a zero UTC offset is treated as a naive datetime and
//     any other offset is rejected, because Go cannot tell naive from aware as Python can;
//   - any other type is an error, because Python's write() raises TypeError for it.
//
// The classification makes "=..." tokens formulas and URL-like tokens hyperlinks. That is xlsxwriter's behaviour,
// copied on purpose and accepted as a documented formula-injection risk.
//
// A URL longer than xlsxwriter's limit yields a valueEmpty whose text is the warning, and an unusable link (for
// example "file://" with no path) yields an error. The returned widthText is Python's str() of the content.
func convertRawToken(content any) (cellValue, error) {
	switch x := content.(type) {
	case nil:
		return cellValue{kind: valueBlank, widthText: pyconv.Str(nil)}, nil
	case bool:
		return cellValue{kind: valueBool, boolean: x, widthText: pyconv.Str(x)}, nil
	case string:
		return tokenFromString(x)
	case json.Number:
		return tokenFromJSONNumber(x)
	case time.Time:
		return tokenFromTime(x)
	case *time.Time:
		if x == nil {
			return convertRawToken(nil)
		}

		return tokenFromTime(*x)
	case float64:
		return cellNumber(x, pyconv.Str(x))
	case float32:
		return cellNumber(float64(x), pyconv.Str(x))
	}

	return tokenFromReflect(content)
}

// tokenFromString classifies a string like Worksheet._write_token_as_string. The widthText of the result is s itself
// whatever the kind, so an ignored URL still counts for the column width.
func tokenFromString(s string) (cellValue, error) {
	v := cellValue{widthText: s}

	switch xlsxcompat.ClassifyString(s) {
	case xlsxcompat.KindBlank:
		v.kind = valueBlank
	case xlsxcompat.KindFormula, xlsxcompat.KindArrayFormula:
		v.kind = valueFormula
		v.formula = xlsxcompat.PrepareFormula(s)
	case xlsxcompat.KindURL:
		return tokenFromURL(v, s)
	default:
		v.kind = valueString
		v.text = s
	}

	return v, nil
}

// tokenFromURL parses a URL-like string into v. A link over the length limit becomes a valueEmpty with a warning,
// like xlsxwriter, which warns and writes nothing.
func tokenFromURL(v cellValue, s string) (cellValue, error) {
	u, err := xlsxcompat.ParseURL(s)

	switch {
	case errors.Is(err, xlsxcompat.ErrURLTooLong):
		v.kind = valueEmpty
		v.text = fmt.Sprintf("ignoring URL: link or anchor over %d characters exceeds Excel's limit", xlsxcompat.MaxURLLength)
	case err != nil:
		return cellValue{}, fmt.Errorf("%w: %w", ErrCellConversion, err)
	default:
		v.kind = valueURL
		v.url = u
		v.text = u.Text
	}

	return v, nil
}

// tokenFromJSONNumber converts a decoded JSON number. Python's int and float both end in write_number, which stores a
// float64.
func tokenFromJSONNumber(n json.Number) (cellValue, error) {
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil {
		return cellValue{}, fmt.Errorf("%w: number %q: %w", ErrCellConversion, string(n), err)
	}

	return cellNumber(f, pyconv.Str(n))
}

// tokenFromReflect handles the remaining Go types: named numeric, boolean and string types, and pointers to any of
// them. Everything else is the Python TypeError case.
func tokenFromReflect(content any) (cellValue, error) {
	rv := reflect.ValueOf(content)

	switch rv.Kind() {
	case reflect.Pointer:
		if rv.IsNil() {
			return convertRawToken(nil)
		}

		return convertRawToken(rv.Elem().Interface())
	case reflect.Bool:
		return convertRawToken(rv.Bool())
	case reflect.String:
		return tokenFromString(rv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return cellNumber(float64(rv.Int()), pyconv.Str(content))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return cellNumber(float64(rv.Uint()), pyconv.Str(content))
	case reflect.Float32, reflect.Float64:
		return cellNumber(rv.Float(), pyconv.Str(content))
	}

	return cellValue{}, fmt.Errorf("%w: unsupported content type %T", ErrCellConversion, content)
}

// tokenFromTime converts a time to its Excel date serial, written as a plain number (xlsxwriter applies the cell's own
// format, so it shows as a number). Python's write() raises TypeError for a timezone-aware datetime and accepts a
// naive one; Go cannot tell the two apart, so a time with a zero UTC offset is treated as naive and a time with any
// other offset is rejected. The wall-clock reading is converted, with no timezone shift.
func tokenFromTime(t time.Time) (cellValue, error) {
	if _, offset := t.Zone(); offset != 0 {
		return cellValue{}, fmt.Errorf("%w: Excel has no timezones in datetimes (offset %d s)", ErrCellConversion, offset)
	}

	return cellNumber(cellSerial(t), cellNaiveStr(t))
}

// cellNaiveStr renders t like Python's str() of a naive datetime, which is what the width calculation measures once
// the time is treated as naive: "YYYY-MM-DD HH:MM:SS", plus ".ffffff" when there are microseconds.
func cellNaiveStr(t time.Time) string {
	if t.Nanosecond()/1000 == 0 {
		return t.Format("2006-01-02 15:04:05")
	}

	return t.Format("2006-01-02 15:04:05.000000")
}

// cellSerial reproduces xlsxwriter's _datetime_to_excel_datetime for the 1900 date system: days since 1899-12-31 plus
// the fraction of the day (microsecond precision), the 1900-01-01 adjustment, and the leap-year bug of 1900.
func cellSerial(t time.Time) float64 {
	wall := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
	epoch := time.Date(1899, time.December, 31, 0, 0, 0, 0, time.UTC)

	const daySeconds = 86400

	secs := wall.Unix() - epoch.Unix()
	days := secs / daySeconds
	rem := secs % daySeconds

	if rem < 0 {
		days--
		rem += daySeconds
	}

	micro := float64(t.Nanosecond() / 1000)
	serial := float64(days) + (float64(rem)+micro/1e6)/daySeconds

	if t.Year() == 1900 && t.Month() == time.January && t.Day() == 1 {
		serial--
	}

	if serial >= 60 {
		serial++
	}

	return serial
}

// cellFinite reports whether f is neither NaN nor an infinity.
func cellFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
