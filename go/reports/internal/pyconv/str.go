package pyconv

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// pyNone is the Python str() of None.
const pyNone = "None"

// Str returns what Python's str() would return for v: "None" for nil,
// "True"/"False" for booleans, decimal text for integers, the float repr (see
// [FormatFloat]) for floats, the string itself, and str(datetime) for times.
// Composite values use Go's "%v" formatting (a documented deviation).
func Str(v any) string {
	switch x := v.(type) {
	case nil:
		return pyNone
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case float32:
		return FormatFloat(float64(x))
	case float64:
		return FormatFloat(x)
	case json.Number:
		return numberStr(x)
	case time.Time:
		return formatTime(x)
	case *time.Time:
		if x == nil {
			return pyNone
		}
		return formatTime(*x)
	}
	if n, ok := intValue(v); ok {
		return n.String()
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return pyNone
		}
		return Str(rv.Elem().Interface())
	}
	return fmt.Sprintf("%v", v)
}

// numberStr renders a json.Number the way Python renders the value json.loads
// would have produced for the same literal: a normalised int, or a float repr.
// A literal that is not a valid number is returned unchanged.
func numberStr(n json.Number) string {
	s := string(n)
	if !strings.ContainsAny(s, ".eE") {
		if b, ok := new(big.Int).SetString(s, 10); ok {
			return b.String()
		}
		return s
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !math.IsInf(f, 0) {
		return s
	}
	return FormatFloat(f)
}

// FormatFloat returns the Python repr of f: the shortest digits that
// round-trip, a ".0" suffix for integral values, scientific notation when the
// decimal exponent is below -4 or at least 16 ("1e+16", "1e-05"), and "inf",
// "-inf", "nan" and "-0.0" for the special values.
func FormatFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}
	// 'e' with precision -1 yields the shortest round-trip digits as
	// "d.ddde±XX", from which both layouts are derived.
	mant, expStr, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	exp, _ := strconv.Atoi(expStr)
	digits := strings.Replace(mant, ".", "", 1)
	if exp < -4 || exp >= 16 {
		return sign + scientific(digits, exp)
	}
	return sign + positional(digits, exp)
}

// scientific lays out digits d1d2... with decimal exponent exp as
// "d1.d2...e±XX", with at least two exponent digits.
func scientific(digits string, exp int) string {
	var b strings.Builder
	b.WriteByte(digits[0])
	if len(digits) > 1 {
		b.WriteByte('.')
		b.WriteString(digits[1:])
	}
	b.WriteByte('e')
	if exp < 0 {
		b.WriteByte('-')
		exp = -exp
	} else {
		b.WriteByte('+')
	}
	if exp < 10 {
		b.WriteByte('0')
	}
	b.WriteString(strconv.Itoa(exp))
	return b.String()
}

// positional lays out digits with decimal exponent exp (-4 <= exp < 16) in
// plain decimal notation, always with a fractional part.
func positional(digits string, exp int) string {
	switch {
	case exp < 0:
		return "0." + strings.Repeat("0", -exp-1) + digits
	case len(digits) <= exp+1:
		return digits + strings.Repeat("0", exp+1-len(digits)) + ".0"
	default:
		return digits[:exp+1] + "." + digits[exp+1:]
	}
}

// formatTime renders t like Python's str(datetime): "YYYY-MM-DD HH:MM:SS",
// then ".ffffff" when the microsecond is non-zero, then the UTC offset as
// "+HH:MM" (with ":SS" when the offset has seconds).
func formatTime(t time.Time) string {
	s := fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d",
		t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
	if us := t.Nanosecond() / 1000; us != 0 {
		s += fmt.Sprintf(".%06d", us)
	}
	_, off := t.Zone()
	sign := byte('+')
	if off < 0 {
		sign = '-'
		off = -off
	}
	s += fmt.Sprintf("%c%02d:%02d", sign, off/3600, off%3600/60)
	if sec := off % 60; sec != 0 {
		s += fmt.Sprintf(":%02d", sec)
	}
	return s
}
