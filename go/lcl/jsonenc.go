package lcl

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode/utf8"
)

const hexDigits = "0123456789abcdef"

// Dumps serializes a value exactly like Python's json.dumps with default arguments: ", " and ": " separators,
// ensure_ascii, repr-style floats, NaN/Infinity tokens and insertion-ordered objects.
func Dumps(v Value) (string, error) {
	var b strings.Builder
	if err := dumpValue(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

func dumpValue(b *strings.Builder, v Value) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case *big.Int:
		s, err := intToStr(x)
		if err != nil {
			return err
		}
		b.WriteString(s)
	case float64:
		b.WriteString(dumpFloat(x))
	case string:
		dumpString(b, x)
	case *List:
		b.WriteByte('[')
		for i, it := range x.Items {
			if i > 0 {
				b.WriteString(", ")
			}
			if err := dumpValue(b, it); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case *Dict:
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteString(", ")
			}
			dumpString(b, k)
			b.WriteString(": ")
			if err := dumpValue(b, x.vals[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return fmt.Errorf("Object of type %s is not JSON serializable", typeName(v)) //nolint:staticcheck
	}
	return nil
}

func dumpFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	return floatRepr(f)
}

// dumpString writes a JSON string literal with ensure_ascii escaping.
func dumpString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		case r < 0x10000:
			writeU(b, r)
		default:
			r -= 0x10000
			writeU(b, 0xd800+(r>>10))
			writeU(b, 0xdc00+(r&0x3ff))
		}
	}
	b.WriteByte('"')
}

func writeU(b *strings.Builder, r rune) {
	b.WriteString(`\u`)
	for shift := 12; shift >= 0; shift -= 4 {
		b.WriteByte(hexDigits[(r>>uint(shift))&0xf])
	}
}

// dumpStringValue serializes a Go string as a JSON string literal.
func dumpStringValue(s string) string {
	var b strings.Builder
	dumpString(&b, s)
	return b.String()
}
