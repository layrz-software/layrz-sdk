package lcl

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxIntDigits is CPython's default int<->str conversion limit.
const maxIntDigits = 4300

const intStrLimitMsg = "Exceeds the limit (4300 digits) for integer string conversion; " +
	"use sys.set_int_max_str_digits() to increase the limit"

var errIntStrLimit = errors.New(intStrLimitMsg) //nolint:staticcheck // CPython message

// intToStr renders an int, enforcing CPython's digit limit.
func intToStr(i *big.Int) (string, error) {
	if i.BitLen() > 14300 {
		return "", errIntStrLimit
	}
	s := i.String()
	if len(strings.TrimPrefix(s, "-")) > maxIntDigits {
		return "", errIntStrLimit
	}
	return s, nil
}

// pyStr implements str(v).
func pyStr(v Value) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return pyRepr(v)
}

// pyRepr implements repr(v).
func pyRepr(v Value) (string, error) {
	switch x := v.(type) {
	case nil:
		return litNone, nil
	case bool:
		if x {
			return litTrue, nil
		}
		return litFalse, nil
	case *big.Int:
		return intToStr(x)
	case float64:
		return floatRepr(x), nil
	case string:
		return reprString(x), nil
	case *List:
		parts := make([]string, 0, len(x.Items))
		for _, it := range x.Items {
			s, err := pyRepr(it)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case *Dict:
		parts := make([]string, 0, x.Len())
		for _, k := range x.keys {
			s, err := pyRepr(x.vals[k])
			if err != nil {
				return "", err
			}
			parts = append(parts, reprString(k)+": "+s)
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	case *funcValue:
		return "<bound method LclCore." + x.name + ">", nil
	}
	return "", fmt.Errorf("cannot represent %T", v)
}

// reprString implements repr(str): quote choice and escapes follow CPython.
func reprString(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x7f || unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			b.WriteString(escapeRune(r))
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// escapeRune renders a code point as \xNN, \uNNNN or \UNNNNNNNN like Python's repr and codec errors.
func escapeRune(r rune) string {
	switch {
	case r < 0x100:
		return fmt.Sprintf(`\x%02x`, r)
	case r < 0x10000:
		return fmt.Sprintf(`\u%04x`, r)
	}
	return fmt.Sprintf(`\U%08x`, r)
}

// isPySpace reports whether r is whitespace for str.strip() and numeric parsing.
func isPySpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// digitValue returns the decimal value of an ASCII or Unicode Nd digit.
func digitValue(r rune) (int, bool) {
	if r >= '0' && r <= '9' {
		return int(r - '0'), true
	}
	if r < utf8.RuneSelf || !unicode.Is(unicode.Nd, r) {
		return 0, false
	}
	start := r
	for unicode.Is(unicode.Nd, start-1) {
		start--
	}
	return int(r-start) % 10, true
}

// pyInt implements int(v).
func pyInt(v Value) (*big.Int, error) {
	switch x := v.(type) {
	case bool, *big.Int:
		return toBig(x), nil
	case float64:
		if err := checkFiniteForInt(x); err != nil {
			return nil, err
		}
		return floatToBig(x), nil
	case string:
		i, ok := parseIntBase(x, 10)
		if !ok {
			return nil, fmt.Errorf("invalid literal for int() with base 10: %s", reprString(x))
		}
		return i, nil
	}
	return nil, fmt.Errorf(
		"int() argument must be a string, a bytes-like object or a real number, not '%s'", typeName(v))
}

// parseIntBase parses a string like int(s, base) for base 10 or 16: surrounding whitespace, a sign, a 0x prefix
// (base 16 only), Unicode digits and single underscores between digits.
func parseIntBase(s string, base int) (*big.Int, bool) {
	runes := []rune(strings.TrimFunc(s, isPySpace))
	i, neg := 0, false
	if i < len(runes) && (runes[i] == '+' || runes[i] == '-') {
		neg = runes[i] == '-'
		i++
	}
	prevUnderscore := true // an underscore is only legal between digits (or right after a 0x prefix)
	if base == 16 && i+1 < len(runes) && runes[i] == '0' && (runes[i+1] == 'x' || runes[i+1] == 'X') {
		i += 2
		prevUnderscore = false
	}
	var digits strings.Builder
	for ; i < len(runes); i++ {
		r := runes[i]
		if r == '_' {
			if prevUnderscore {
				return nil, false
			}
			prevUnderscore = true
			continue
		}
		d, ok := digitValue(r)
		if !ok && base == 16 {
			d, ok = hexLetter(r)
		}
		if !ok || d >= base {
			return nil, false
		}
		digits.WriteString(strconv.FormatInt(int64(d), 16))
		prevUnderscore = false
	}
	if digits.Len() == 0 || prevUnderscore {
		return nil, false
	}
	n, ok := new(big.Int).SetString(digits.String(), base)
	if !ok {
		return nil, false
	}
	if neg {
		n.Neg(n)
	}
	return n, true
}

func hexLetter(r rune) (int, bool) {
	switch {
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10, true
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10, true
	}
	return 0, false
}

// pyFloat implements float(v).
func pyFloat(v Value) (float64, error) {
	switch x := v.(type) {
	case bool, *big.Int, float64:
		return numToFloat(x)
	case string:
		f, ok := parsePyFloat(x)
		if !ok {
			return 0, fmt.Errorf("could not convert string to float: %s", reprString(x))
		}
		return f, nil
	}
	return 0, fmt.Errorf("float() argument must be a string or a real number, not '%s'", typeName(v))
}

// parsePyFloat parses the text forms float() accepts: decimal and exponent notation with underscores between
// digits, Unicode digits, and the inf/infinity/nan spellings (case-insensitive, optionally signed).
func parsePyFloat(s string) (float64, bool) {
	t := strings.TrimFunc(s, isPySpace)
	var norm strings.Builder
	for _, r := range t {
		if d, ok := digitValue(r); ok {
			norm.WriteByte(byte('0' + d))
			continue
		}
		norm.WriteRune(r)
	}
	t = norm.String()
	body := strings.TrimLeft(t, "+-")
	if len(t)-len(body) > 1 {
		return 0, false
	}
	switch strings.ToLower(body) {
	case "nan":
		return math.NaN(), true
	case "inf", "infinity":
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	}
	if !validFloatSyntax(body) {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(t, "_", ""), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, false
	}
	return f, true
}

// validFloatSyntax checks digit(_digit)* [. [digits]] [e[+-]digits] with at least one mantissa digit.
func validFloatSyntax(s string) bool {
	i := 0
	scanDigits := func() int {
		n := 0
		for i < len(s) {
			switch {
			case s[i] >= '0' && s[i] <= '9':
				n++
				i++
			case s[i] == '_' && n > 0 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
				i++
			default:
				return n
			}
		}
		return n
	}
	mant := scanDigits()
	if i < len(s) && s[i] == '.' {
		i++
		mant += scanDigits()
	}
	if mant == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if scanDigits() == 0 {
			return false
		}
	}
	return i == len(s)
}
