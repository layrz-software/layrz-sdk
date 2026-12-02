package lcl

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxJSONDepth = 1000

// DecodeJSON parses JSON text the way Python's json.loads does for the data LCL consumes: integers stay integers
// (arbitrary precision), numbers with a fraction or exponent become floats, object key order is preserved and the
// NaN, Infinity and -Infinity tokens are accepted.
func DecodeJSON(data []byte) (Value, error) {
	d := &jsonDecoder{src: data}
	d.skipSpace()
	v, err := d.value(0)
	if err != nil {
		return nil, err
	}
	d.skipSpace()
	if d.pos != len(d.src) {
		return nil, d.errorf("Extra data")
	}
	return v, nil
}

type jsonDecoder struct {
	src []byte
	pos int
}

func (d *jsonDecoder) errorf(msg string) error {
	return fmt.Errorf("%s: char %d", msg, d.pos)
}

func (d *jsonDecoder) skipSpace() {
	for d.pos < len(d.src) {
		switch d.src[d.pos] {
		case ' ', '\t', '\n', '\r':
			d.pos++
		default:
			return
		}
	}
}

func (d *jsonDecoder) literal(word string, v Value) (Value, bool) {
	if strings.HasPrefix(string(d.src[d.pos:min(len(d.src), d.pos+len(word))]), word) {
		d.pos += len(word)
		return v, true
	}
	return nil, false
}

func (d *jsonDecoder) value(depth int) (Value, error) {
	if depth > maxJSONDepth {
		return nil, errors.New("maximum recursion depth exceeded")
	}
	if d.pos >= len(d.src) {
		return nil, d.errorf("Expecting value")
	}
	switch c := d.src[d.pos]; {
	case c == '{':
		return d.object(depth)
	case c == '[':
		return d.array(depth)
	case c == '"':
		return d.str()
	case c == '-' || (c >= '0' && c <= '9'):
		return d.number()
	}
	for _, lit := range []struct {
		word string
		val  Value
	}{{"null", nil}, {"true", true}, {"false", false}, {"NaN", nan()}, {"Infinity", inf(1)}} {
		if v, ok := d.literal(lit.word, lit.val); ok {
			return v, nil
		}
	}
	return nil, d.errorf("Expecting value")
}

func (d *jsonDecoder) object(depth int) (Value, error) {
	d.pos++
	out := NewDict()
	d.skipSpace()
	if d.pos < len(d.src) && d.src[d.pos] == '}' {
		d.pos++
		return out, nil
	}
	for {
		d.skipSpace()
		if d.pos >= len(d.src) || d.src[d.pos] != '"' {
			return nil, d.errorf("Expecting property name enclosed in double quotes")
		}
		k, err := d.str()
		if err != nil {
			return nil, err
		}
		d.skipSpace()
		if d.pos >= len(d.src) || d.src[d.pos] != ':' {
			return nil, d.errorf("Expecting ':' delimiter")
		}
		d.pos++
		d.skipSpace()
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out.Set(k.(string), v)
		d.skipSpace()
		if d.pos < len(d.src) && d.src[d.pos] == ',' {
			d.pos++
			continue
		}
		if d.pos < len(d.src) && d.src[d.pos] == '}' {
			d.pos++
			return out, nil
		}
		return nil, d.errorf("Expecting ',' delimiter")
	}
}

func (d *jsonDecoder) array(depth int) (Value, error) {
	d.pos++
	out := &List{}
	d.skipSpace()
	if d.pos < len(d.src) && d.src[d.pos] == ']' {
		d.pos++
		return out, nil
	}
	for {
		d.skipSpace()
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, v)
		d.skipSpace()
		if d.pos < len(d.src) && d.src[d.pos] == ',' {
			d.pos++
			continue
		}
		if d.pos < len(d.src) && d.src[d.pos] == ']' {
			d.pos++
			return out, nil
		}
		return nil, d.errorf("Expecting ',' delimiter")
	}
}

func (d *jsonDecoder) number() (Value, error) {
	start := d.pos
	if d.src[d.pos] == '-' {
		d.pos++
		if v, ok := d.literal("Infinity", inf(-1)); ok {
			return v, nil
		}
	}
	switch {
	case d.pos < len(d.src) && d.src[d.pos] == '0':
		d.pos++
	case d.pos < len(d.src) && d.src[d.pos] >= '1' && d.src[d.pos] <= '9':
		d.skipDigits()
	default:
		d.pos = start
		return nil, d.errorf("Expecting value")
	}
	isFloat := false
	if d.pos+1 < len(d.src) && d.src[d.pos] == '.' && isDigit(d.src[d.pos+1]) {
		isFloat = true
		d.pos++
		d.skipDigits()
	}
	if d.pos < len(d.src) && (d.src[d.pos] == 'e' || d.src[d.pos] == 'E') {
		p := d.pos + 1
		if p < len(d.src) && (d.src[p] == '+' || d.src[p] == '-') {
			p++
		}
		if p < len(d.src) && isDigit(d.src[p]) {
			isFloat = true
			d.pos = p
			d.skipDigits()
		}
	}
	if !isFloat {
		return d.intValue(start)
	}
	f, err := strconv.ParseFloat(string(d.src[start:d.pos]), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return nil, d.errorf("Expecting value")
	}
	return f, nil
}

func (d *jsonDecoder) intValue(start int) (Value, error) {
	i, ok := new(big.Int).SetString(string(d.src[start:d.pos]), 10)
	if !ok {
		return nil, d.errorf("Expecting value")
	}
	return i, nil
}

func (d *jsonDecoder) skipDigits() {
	for d.pos < len(d.src) && isDigit(d.src[d.pos]) {
		d.pos++
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// str decodes a JSON string literal. Lone surrogate escapes become U+FFFD.
func (d *jsonDecoder) str() (Value, error) {
	d.pos++
	var b strings.Builder
	for d.pos < len(d.src) {
		c := d.src[d.pos]
		switch {
		case c == '"':
			d.pos++
			return b.String(), nil
		case c == '\\':
			if err := d.escape(&b); err != nil {
				return nil, err
			}
		case c < 0x20:
			return nil, d.errorf("Invalid control character at")
		default:
			r, size := utf8.DecodeRune(d.src[d.pos:])
			b.WriteRune(r)
			d.pos += size
		}
	}
	return nil, d.errorf("Unterminated string starting at")
}

func (d *jsonDecoder) escape(b *strings.Builder) error {
	d.pos++
	if d.pos >= len(d.src) {
		return d.errorf("Unterminated string starting at")
	}
	c := d.src[d.pos]
	d.pos++
	simple := map[byte]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}
	if r, ok := simple[c]; ok {
		b.WriteRune(r)
		return nil
	}
	if c != 'u' {
		return d.errorf("Invalid \\escape")
	}
	r, err := d.hex4()
	if err != nil {
		return err
	}
	if r >= 0xd800 && r < 0xdc00 && d.pos+1 < len(d.src) && d.src[d.pos] == '\\' && d.src[d.pos+1] == 'u' {
		save := d.pos
		d.pos += 2
		lo, err := d.hex4()
		if err == nil && lo >= 0xdc00 && lo < 0xe000 {
			b.WriteRune(0x10000 + (r-0xd800)<<10 + (lo - 0xdc00))
			return nil
		}
		d.pos = save
	}
	b.WriteRune(r)
	return nil
}

func (d *jsonDecoder) hex4() (rune, error) {
	if d.pos+4 > len(d.src) {
		return 0, d.errorf("Invalid \\uXXXX escape")
	}
	n, err := strconv.ParseUint(string(d.src[d.pos:d.pos+4]), 16, 32)
	if err != nil {
		return 0, d.errorf("Invalid \\uXXXX escape")
	}
	d.pos += 4
	return rune(n), nil
}
