package entities

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// toFloat64 converts the numeric types found in decoded JSON maps to *float64.
// It accepts float and integer kinds plus json.Number; bool and every other type yield nil.
func toFloat64(v any) *float64 {
	var f float64
	switch n := v.(type) {
	case float64:
		f = n
	case float32:
		f = float64(n)
	case int:
		f = float64(n)
	case int8:
		f = float64(n)
	case int16:
		f = float64(n)
	case int32:
		f = float64(n)
	case int64:
		f = float64(n)
	case uint:
		f = float64(n)
	case uint8:
		f = float64(n)
	case uint16:
		f = float64(n)
	case uint32:
		f = float64(n)
	case uint64:
		f = float64(n)
	case json.Number:
		parsed, err := n.Float64()
		if err != nil {
			return nil
		}
		f = parsed
	default:
		return nil
	}
	return &f
}

// isIntegralLiteral reports whether a JSON number literal has no fraction or exponent,
// i.e. whether Python's json module would decode it as int rather than float.
func isIntegralLiteral(literal string) bool {
	return !strings.ContainsAny(literal, ".eE")
}

// positionValue normalizes a raw telemetry value for the position map, mirroring Python's
// isinstance(value, (float, int)) filter while preserving the int/float distinction:
// integral-typed inputs (Go integer kinds and integral json.Number literals) become int64,
// everything else numeric becomes float64. Bool and non-numeric values are rejected.
func positionValue(v any) (any, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint8:
		return int64(n), true
	case uint16:
		return int64(n), true
	case uint32:
		return int64(n), true
	case json.Number:
		if isIntegralLiteral(n.String()) {
			if i, err := n.Int64(); err == nil {
				return i, true
			}
		}
	}
	if f := toFloat64(v); f != nil {
		return *f, true
	}
	return nil, false
}

// pyNumberRepr renders a position value like Python's str() does inside an f-string:
// integers as plain decimals and floats using repr formatting.
func pyNumberRepr(v any) string {
	if normalized, ok := positionValue(v); ok {
		if i, isInt := normalized.(int64); isInt {
			return strconv.FormatInt(i, 10)
		}
		return pyFloatRepr(normalized.(float64))
	}
	return fmt.Sprint(v)
}

// pointWKT formats a WKT point exactly like Python's f'POINT({longitude} {latitude})'.
func pointWKT(longitude, latitude any) string {
	return "POINT(" + pyNumberRepr(longitude) + " " + pyNumberRepr(latitude) + ")"
}

// pyFloatRepr formats a float64 like Python's repr(float): the shortest string that round-trips,
// in scientific notation when the decimal exponent is below -4 or at least 16, with a two-digit
// minimum exponent, and with a trailing ".0" on integral values in positional notation.
func pyFloatRepr(f float64) string {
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
