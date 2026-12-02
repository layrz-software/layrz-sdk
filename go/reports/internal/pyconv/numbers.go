package pyconv

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrValue mirrors Python's ValueError: the caller falls back to the raw
	// content.
	ErrValue = errors.New("pyconv: value error")
	// ErrType mirrors Python's TypeError/AttributeError: the caller fails.
	ErrType = errors.New("pyconv: type error")
)

// Int emulates Python's int(v). Booleans give 0/1, floats truncate toward
// zero, and strings are parsed after trimming surrounding whitespace, with an
// optional sign and single underscores between ASCII digits ("1_000").
// Strings such as "1.5", NaN and finite values that do not fit in int64 give
// [ErrValue]. Infinities give [ErrType], because Python raises OverflowError
// (not a ValueError) and the exporter does not catch it. nil, times, slices
// and maps also give [ErrType].
func Int(v any) (int64, error) {
	switch x := v.(type) {
	case nil, time.Time, *time.Time:
		return 0, ErrType
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		return parseInt(x)
	case float32:
		return truncFloat(float64(x))
	case float64:
		return truncFloat(x)
	case json.Number:
		return jsonNumberInt(x)
	}
	if n, ok := intValue(v); ok {
		if !n.IsInt64() {
			return 0, ErrValue
		}
		return n.Int64(), nil
	}
	return derefInt(v)
}

// derefInt follows non-nil pointers for Int and rejects every other kind.
func derefInt(v any) (int64, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		return Int(rv.Elem().Interface())
	}
	return 0, ErrType
}

// truncFloat converts f to int64, truncating toward zero. Infinities give
// ErrType, NaN and out-of-range finite values give ErrValue.
func truncFloat(f float64) (int64, error) {
	if math.IsInf(f, 0) {
		return 0, ErrType // Python raises OverflowError, which is not caught
	}
	if math.IsNaN(f) {
		return 0, ErrValue
	}
	f = math.Trunc(f)
	// float64(MaxInt64) rounds up to 2^63, which is itself out of range.
	if f >= math.MaxInt64 || f < math.MinInt64 {
		return 0, ErrValue
	}
	return int64(f), nil
}

// jsonNumberInt applies int() to a json.Number: integer semantics when the
// literal has no fraction or exponent, float truncation otherwise.
func jsonNumberInt(n json.Number) (int64, error) {
	s := string(n)
	if !strings.ContainsAny(s, ".eE") {
		return parseInt(s)
	}
	f, err := Float(n)
	if err != nil {
		return 0, err
	}
	return truncFloat(f)
}

// parseInt parses a Python int literal: optional sign, ASCII digits with
// single underscores between digits, surrounded by optional whitespace.
func parseInt(s string) (int64, error) {
	s = strings.TrimSpace(s)
	sign, body := splitSign(s)
	if !validDigitRun(body) {
		return 0, ErrValue
	}
	b, ok := new(big.Int).SetString(strings.ReplaceAll(body, "_", ""), 10)
	if !ok {
		return 0, ErrValue
	}
	if sign == "-" {
		b.Neg(b)
	}
	if !b.IsInt64() {
		return 0, ErrValue
	}
	return b.Int64(), nil
}

// Float emulates Python's float(v). Booleans give 0/1; strings are parsed
// after trimming whitespace and accept a sign, underscores between digits, an
// exponent, and "inf", "infinity" and "nan" in any case. Unparsable strings
// give [ErrValue]; nil, times, slices and maps give [ErrType]. Literals beyond
// the float64 range give an infinity, as in Python.
func Float(v any) (float64, error) {
	switch x := v.(type) {
	case nil, time.Time, *time.Time:
		return 0, ErrType
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		return parseFloat(x)
	case float32:
		return float64(x), nil
	case float64:
		return x, nil
	case json.Number:
		return parseFloat(string(x))
	}
	if n, ok := intValue(v); ok {
		f, _ := new(big.Float).SetInt(n).Float64()
		return f, nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		return Float(rv.Elem().Interface())
	}
	return 0, ErrType
}

// parseFloat parses a Python float literal.
func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	sign, body := splitSign(s)
	switch strings.ToLower(body) {
	case "inf", "infinity":
		return signed(sign, math.Inf(1)), nil
	case "nan":
		return signed(sign, math.NaN()), nil
	}
	if !validFloatBody(body) {
		return 0, ErrValue
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(body, "_", ""), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, ErrValue
	}
	return signed(sign, f), nil
}

// signed negates f when sign is "-".
func signed(sign string, f float64) float64 {
	if sign == "-" {
		return -f
	}
	return f
}

// splitSign separates one leading '+' or '-' from s.
func splitSign(s string) (sign, rest string) {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		return s[:1], s[1:]
	}
	return "", s
}

// validFloatBody reports whether s (sign already removed) is a decimal float
// literal: digits with an optional fraction and optional exponent, where each
// digit run may contain single underscores between digits.
func validFloatBody(s string) bool {
	mant, exp, hasExp := strings.Cut(strings.ToLower(s), "e")
	if hasExp {
		_, expDigits := splitSign(exp)
		if !validDigitRun(expDigits) {
			return false
		}
	}
	whole, frac, hasDot := strings.Cut(mant, ".")
	if !hasDot {
		return validDigitRun(whole)
	}
	if whole == "" && frac == "" {
		return false
	}
	return (whole == "" || validDigitRun(whole)) && (frac == "" || validDigitRun(frac))
}

// validDigitRun reports whether s is a non-empty run of ASCII digits in which
// single underscores may appear between digits.
func validDigitRun(s string) bool {
	if s == "" {
		return false
	}
	prevDigit := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			prevDigit = true
		case c == '_' && prevDigit:
			prevDigit = false
		default:
			return false
		}
	}
	return prevDigit
}
