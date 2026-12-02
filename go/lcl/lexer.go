package lcl

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// tokKind classifies lexer tokens.
type tokKind int

const (
	tokEOF tokKind = iota
	tokName
	tokNumber
	tokString
	tokOp
	tokNewline
)

// msgBadDecimal is the SyntaxError text for a malformed numeric literal.
const msgBadDecimal = "invalid decimal literal"

// maxBracketDepth is CPython's limit for nested parentheses.
const maxBracketDepth = 200

// token is one lexical unit.
type token struct {
	kind tokKind
	text string
	val  Value
	line int
}

type bracket struct {
	ch   byte
	line int
}

// lexer produces tokens on demand so that lexical errors surface in the same order CPython reports them.
type lexer struct {
	src         string
	pos         int
	line        int
	stack       []bracket
	started     bool
	lastNewline bool
}

func newLexer(src string) *lexer {
	return &lexer{src: strings.TrimLeft(src, " \t"), line: 1, lastNewline: true}
}

var operators = []string{
	"**=", "//=", ">>=", "<<=", "...",
	"**", "//", "<<", ">>", "<=", ">=", "==", "!=", "->", ":=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "@=",
	"+", "-", "*", "/", "%", "&", "|", "^", "~", "<", ">", "(", ")", "[", "]", "{", "}", ",", ":", ".", ";", "=", "@",
}

func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r)
}

func (l *lexer) emit(t token) token {
	l.started = true
	l.lastNewline = t.kind == tokNewline
	return t
}

// next returns the next token or a lexical error.
func (l *lexer) next() (token, error) {
	for {
		if l.pos >= len(l.src) {
			return l.eof()
		}
		c := l.src[l.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\f':
			l.pos++
		case c == '#':
			for l.pos < len(l.src) && l.src[l.pos] != '\n' && l.src[l.pos] != '\r' {
				l.pos++
			}
		case c == '\n' || c == '\r':
			line := l.line
			if c == '\r' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '\n' {
				l.pos++
			}
			l.pos++
			l.line++
			if len(l.stack) == 0 && !l.lastNewline {
				return l.emit(token{kind: tokNewline, line: line}), nil
			}
		case c == '\\':
			if err := l.lineContinuation(); err != nil {
				return token{}, err
			}
		case c >= '0' && c <= '9', c == '.' && l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1]):
			return l.number()
		case c == '"' || c == '\'':
			return l.str("")
		default:
			r, _ := utf8.DecodeRuneInString(l.src[l.pos:])
			if isIdentStart(r) {
				return l.name()
			}
			return l.operator()
		}
	}
}

func (l *lexer) eof() (token, error) {
	if n := len(l.stack); n > 0 {
		top := l.stack[n-1]
		return token{}, &syntaxError{msg: fmt.Sprintf("'%c' was never closed", top.ch), line: top.line}
	}
	line := l.line
	if !l.started {
		line = 0
	}
	return token{kind: tokEOF, line: line}, nil
}

func (l *lexer) lineContinuation() error {
	p := l.pos + 1
	if p < len(l.src) && l.src[p] == '\r' {
		p++
	}
	if p < len(l.src) && l.src[p] == '\n' {
		l.pos = p + 1
		l.line++
		return nil
	}
	if p >= len(l.src) {
		return &syntaxError{msg: "unexpected EOF while parsing", line: l.line}
	}
	return &syntaxError{msg: "unexpected character after line continuation character", line: l.line}
}

func (l *lexer) name() (token, error) {
	start := l.pos
	for l.pos < len(l.src) {
		r, size := utf8.DecodeRuneInString(l.src[l.pos:])
		if !isIdentPart(r) {
			break
		}
		l.pos += size
	}
	text := l.src[start:l.pos]
	if l.pos < len(l.src) && (l.src[l.pos] == '"' || l.src[l.pos] == '\'') && isStringPrefix(text) {
		return l.str(strings.ToLower(text))
	}
	return l.emit(token{kind: tokName, text: text, line: l.line}), nil
}

func isStringPrefix(s string) bool {
	switch strings.ToLower(s) {
	case "r", "u", "b", "f", "br", "rb", "fr", "rf":
		return true
	}
	return false
}

func (l *lexer) operator() (token, error) {
	for _, op := range operators {
		if !strings.HasPrefix(l.src[l.pos:], op) {
			continue
		}
		l.pos += len(op)
		switch op {
		case "(", "[", "{":
			if len(l.stack) >= maxBracketDepth {
				return token{}, &syntaxError{msg: "too many nested parentheses", line: l.line}
			}
			l.stack = append(l.stack, bracket{ch: op[0], line: l.line})
		case ")", "]", "}":
			if err := l.closeBracket(op[0]); err != nil {
				return token{}, err
			}
		}
		return l.emit(token{kind: tokOp, text: op, line: l.line}), nil
	}
	return token{}, &syntaxError{msg: "invalid syntax", line: l.line}
}

func (l *lexer) closeBracket(ch byte) error {
	n := len(l.stack)
	if n == 0 {
		return &syntaxError{msg: fmt.Sprintf("unmatched '%c'", ch), line: l.line}
	}
	open := l.stack[n-1].ch
	want := map[byte]byte{'(': ')', '[': ']', '{': '}'}[open]
	if want != ch {
		return &syntaxError{
			msg:  fmt.Sprintf("closing parenthesis '%c' does not match opening parenthesis '%c'", ch, open),
			line: l.line,
		}
	}
	l.stack = l.stack[:n-1]
	return nil
}

// number lexes an int or float literal.
func (l *lexer) number() (token, error) {
	start := l.pos
	text, isFloat, err := l.scanNumber()
	if err != nil {
		return token{}, err
	}
	clean := strings.ReplaceAll(text, "_", "")
	if l.pos < len(l.src) {
		r, _ := utf8.DecodeRuneInString(l.src[l.pos:])
		if r == 'j' || r == 'J' {
			return token{}, &unsupportedError{what: "complex literal"}
		}
		if isIdentStart(r) && !startsKeyword(l.src[l.pos:]) {
			return token{}, &syntaxError{msg: msgBadDecimal, line: l.line}
		}
	}
	if isFloat {
		f, perr := strconv.ParseFloat(clean, 64)
		if perr != nil && f == 0 {
			return token{}, &syntaxError{msg: msgBadDecimal, line: l.line}
		}
		return l.emit(token{kind: tokNumber, val: f, text: l.src[start:l.pos], line: l.line}), nil
	}
	return l.intToken(clean, l.src[start:l.pos])
}

func (l *lexer) intToken(clean, raw string) (token, error) {
	base := 10
	digits := clean
	if len(clean) > 2 && clean[0] == '0' {
		switch clean[1] {
		case 'x', 'X':
			base, digits = 16, clean[2:]
		case 'o', 'O':
			base, digits = 8, clean[2:]
		case 'b', 'B':
			base, digits = 2, clean[2:]
		}
	}
	if base == 10 && len(digits) > 1 && digits[0] == '0' && strings.Trim(digits, "0") != "" {
		return token{}, &syntaxError{
			msg:  "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers",
			line: l.line,
		}
	}
	i, ok := new(big.Int).SetString(digits, base)
	if !ok {
		return token{}, &syntaxError{msg: msgBadDecimal, line: l.line}
	}
	return l.emit(token{kind: tokNumber, val: i, text: raw, line: l.line}), nil
}

func startsKeyword(s string) bool {
	for _, kw := range []string{"and", "else", "for", "if", "in", "is", "not", "or"} {
		if strings.HasPrefix(s, kw) {
			return true
		}
	}
	return false
}

// scanNumber advances over a numeric literal and reports whether it is a float.
func (l *lexer) scanNumber() (string, bool, error) {
	start := l.pos
	bad := &syntaxError{msg: msgBadDecimal, line: l.line}
	if l.src[l.pos] == '0' && l.pos+1 < len(l.src) && strings.ContainsRune("xXoObB", rune(l.src[l.pos+1])) {
		l.pos += 2
		for l.pos < len(l.src) && (isHexOrUnderscore(l.src[l.pos])) {
			l.pos++
		}
		return l.src[start:l.pos], false, nil
	}
	isFloat := false
	l.scanDigitRun()
	if l.pos < len(l.src) && l.src[l.pos] == '.' {
		isFloat = true
		l.pos++
		l.scanDigitRun()
	}
	if l.pos < len(l.src) && (l.src[l.pos] == 'e' || l.src[l.pos] == 'E') {
		p := l.pos + 1
		if p < len(l.src) && (l.src[p] == '+' || l.src[p] == '-') {
			p++
		}
		if p < len(l.src) && isDigit(l.src[p]) {
			isFloat = true
			l.pos = p
			l.scanDigitRun()
		}
	}
	text := l.src[start:l.pos]
	if strings.HasSuffix(text, "_") || strings.Contains(text, "__") || strings.Contains(text, "_.") ||
		strings.Contains(text, "._") {
		return "", false, bad
	}
	return text, isFloat, nil
}

func (l *lexer) scanDigitRun() {
	for l.pos < len(l.src) && (isDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
		l.pos++
	}
}

func isHexOrUnderscore(c byte) bool {
	return isDigit(c) || c == '_' || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
