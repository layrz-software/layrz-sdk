package lcl

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// str lexes a string literal. prefix is the lower-cased prefix already consumed (possibly empty).
func (l *lexer) str(prefix string) (token, error) {
	if strings.ContainsAny(prefix, "bf") {
		return token{}, &unsupportedError{what: "bytes and f-string literals"}
	}
	raw := strings.Contains(prefix, "r")
	startLine := l.line
	quote := l.src[l.pos]
	triple := strings.HasPrefix(l.src[l.pos:], strings.Repeat(string(quote), 3))
	if triple {
		l.pos += 3
	} else {
		l.pos++
	}
	var b strings.Builder
	escapedQuote := false // the literal contains a backslash-escaped quote of its own kind
	for {
		if l.pos >= len(l.src) {
			return token{}, l.unterminated(triple, startLine, escapedQuote)
		}
		c := l.src[l.pos]
		switch {
		case c == quote && (!triple || strings.HasPrefix(l.src[l.pos:], strings.Repeat(string(quote), 3))):
			if triple {
				l.pos += 3
			} else {
				l.pos++
			}
			return l.emit(token{kind: tokString, val: b.String(), line: startLine}), nil
		case (c == '\n' || c == '\r') && !triple:
			return token{}, l.unterminated(triple, startLine, escapedQuote)
		case c == '\\':
			escapedQuote = escapedQuote || (l.pos+1 < len(l.src) && l.src[l.pos+1] == quote)
			if err := l.escape(&b, raw); err != nil {
				return token{}, err
			}
		default:
			if c == '\n' {
				l.line++
			}
			r, size := utf8.DecodeRuneInString(l.src[l.pos:])
			b.WriteRune(r)
			l.pos += size
		}
	}
}

func (l *lexer) unterminated(triple bool, startLine int, escapedQuote bool) error {
	kind := "string literal"
	if triple {
		kind = "triple-quoted string literal"
	}
	msg := fmt.Sprintf("unterminated %s (detected at line %d)", kind, l.line)
	if escapedQuote && !triple {
		msg += "; perhaps you escaped the end quote?"
	}
	return &syntaxError{msg: msg, line: startLine}
}

// escape handles a backslash sequence inside a string literal.
func (l *lexer) escape(b *strings.Builder, raw bool) error {
	l.pos++
	if l.pos >= len(l.src) {
		return &syntaxError{msg: "unterminated string literal", line: l.line}
	}
	c := l.src[l.pos]
	if raw {
		b.WriteByte('\\')
		r, size := utf8.DecodeRuneInString(l.src[l.pos:])
		b.WriteRune(r)
		if c == '\n' {
			l.line++
		}
		l.pos += size
		return nil
	}
	simple := map[byte]string{
		'\\': "\\", '\'': "'", '"': "\"", 'a': "\a", 'b': "\b", 'f': "\f", 'n': "\n", 'r': "\r", 't': "\t", 'v': "\v",
	}
	switch {
	case c == '\n':
		l.line++
		l.pos++
	case simple[c] != "":
		b.WriteString(simple[c])
		l.pos++
	case c >= '0' && c <= '7':
		n := 0
		for i := 0; i < 3 && l.pos < len(l.src) && l.src[l.pos] >= '0' && l.src[l.pos] <= '7'; i++ {
			n = n*8 + int(l.src[l.pos]-'0')
			l.pos++
		}
		b.WriteRune(rune(n))
	case c == 'x':
		return l.hexEscape(b, 2, `\xXX`)
	case c == 'u':
		return l.hexEscape(b, 4, `\uXXXX`)
	case c == 'U':
		return l.hexEscape(b, 8, `\UXXXXXXXX`)
	case c == 'N':
		return &unsupportedError{what: `\N{name} escape`}
	default:
		b.WriteByte('\\')
		r, size := utf8.DecodeRuneInString(l.src[l.pos:])
		b.WriteRune(r)
		l.pos += size
	}
	return nil
}

func (l *lexer) hexEscape(b *strings.Builder, digits int, form string) error {
	l.pos++
	if l.pos+digits > len(l.src) {
		return l.escapeError(form)
	}
	n, err := strconv.ParseUint(l.src[l.pos:l.pos+digits], 16, 32)
	if err != nil || strings.ContainsAny(l.src[l.pos:l.pos+digits], "+-_") {
		return l.escapeError(form)
	}
	if n > 0x10ffff {
		return &syntaxError{msg: "(unicode error) 'unicodeescape' codec can't decode bytes: illegal Unicode character",
			line: l.line}
	}
	l.pos += digits
	b.WriteRune(rune(n))
	return nil
}

func (l *lexer) escapeError(form string) error {
	return &syntaxError{
		msg:  fmt.Sprintf("(unicode error) 'unicodeescape' codec can't decode bytes: truncated %s escape", form),
		line: l.line,
	}
}
