package types

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PyFloat is a float64 whose JSON form is Python's repr(float), the text Python's json.dumps
// writes: "0.0", "19.0", "1e-05", "1e+21". Go's encoding/json would write 0, 19, 0.00001 and
// 1e21 instead, which differs byte by byte even though the numeric value is the same.
//
// NaN and the infinities cannot be represented in valid JSON. Python's json.dumps would emit the
// invalid tokens NaN / Infinity; PyFloat.MarshalJSON returns an error instead.
type PyFloat float64

// MarshalJSON writes the float with Python repr formatting. It returns an error for NaN and
// +/-Inf.
func (f PyFloat) MarshalJSON() ([]byte, error) {
	v := float64(f)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, fmt.Errorf("unsupported float value for JSON: %s", FormatPyFloat(v))
	}
	return []byte(FormatPyFloat(v)), nil
}

// PyValue returns v with every float64 (and PyFloat) replaced by a PyFloat, recursing through
// map[string]any, []any and []float64, so json.Marshal of the result writes floats the way
// Python's json.dumps does. json.Number, integers and every other type are returned untouched
// (json.Number is emitted verbatim by encoding/json).
func PyValue(v any) any {
	switch t := v.(type) {
	case float64:
		return PyFloat(t)
	case map[string]any:
		if t == nil {
			return t
		}
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = PyValue(e)
		}
		return out
	case []any:
		if t == nil {
			return t
		}
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = PyValue(e)
		}
		return out
	case []float64:
		if t == nil {
			return t
		}
		out := make([]PyFloat, len(t))
		for i, e := range t {
			out[i] = PyFloat(e)
		}
		return out
	default:
		return v
	}
}

// FormatPyFloat formats a float64 like Python's repr(float): the shortest string that
// round-trips, in scientific notation when the decimal exponent is below -4 or at least 16,
// with a two-digit minimum exponent, and with a trailing ".0" on integral values in positional
// notation. NaN and the infinities render as "nan", "inf" and "-inf" (what Python's str gives);
// they are not valid JSON, see PyFloat.
func FormatPyFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}

	s := strconv.FormatFloat(f, 'e', -1, 64)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}
	mantissa, expText, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(expText)
	digits := strings.Replace(mantissa, ".", "", 1)

	switch {
	case exp < -4 || exp >= 16:
		out := digits[:1]
		if len(digits) > 1 {
			out += "." + digits[1:]
		}
		expSign := "+"
		if exp < 0 {
			expSign = "-"
			exp = -exp
		}
		return fmt.Sprintf("%s%se%s%02d", sign, out, expSign, exp)
	case exp >= 0:
		if len(digits) <= exp+1 {
			return sign + digits + strings.Repeat("0", exp+1-len(digits)) + ".0"
		}
		return sign + digits[:exp+1] + "." + digits[exp+1:]
	default:
		return sign + "0." + strings.Repeat("0", -exp-1) + digits
	}
}
