package lcl

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	msgPatternInvalid = "Pattern should be string, received <class '%s'>"

	// Unicode-aware replacements for Go's ASCII-only \d, \w and \s (Python str patterns are Unicode by default).
	uniDigit = `\p{Nd}`
	uniWord  = `\p{L}\p{N}_`
	uniSpace = `\t\n\v\f\r \x1c-\x1f\x85\xa0\p{Zs}\p{Zl}\p{Zp}`
)

func fnRegex(_ *engine, args []Value) (Value, error) {
	if len(args) != 2 {
		return arity(2, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	text, ok := args[0].(string)
	if !ok {
		return sprintf(msgPatternInvalid, typeName(args[0])), nil
	}
	pattern, ok := args[1].(string)
	if !ok {
		if isUnhashable(args[1]) {
			return nil, fmt.Errorf("cannot use 'tuple' as a dict key (unhashable type: '%s')", typeName(args[1]))
		}
		return nil, fmt.Errorf("first argument must be string or compiled pattern")
	}
	translated, err := translatePattern(pattern)
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(`\A(?:` + translated + `)`)
	if err != nil {
		return nil, err
	}
	return re.MatchString(text), nil
}

// translatePattern converts a Python re pattern into Go RE2 syntax and reports the Python-style errors for
// the most common mistakes (unterminated sets, unbalanced parentheses, nothing to repeat, bad escapes).
func translatePattern(pat string) (string, error) {
	t := &translator{src: []rune(pat)}
	return t.run()
}

type translator struct {
	src     []rune
	out     strings.Builder
	opens   []int
	canRep  bool // the previous item can take a quantifier
	lastRep bool // the previous item was a quantifier
}

func (t *translator) errAt(msg string, pos int) error {
	return fmt.Errorf("%s at position %d", msg, pos)
}

func (t *translator) run() (string, error) {
	for i := 0; i < len(t.src); {
		c := t.src[i]
		var err error
		switch c {
		case '[':
			i, err = t.class(i)
		case '\\':
			i, err = t.escape(i)
		case '(':
			t.opens = append(t.opens, i)
			t.out.WriteRune(c)
			t.canRep, t.lastRep = false, false
			i = t.groupPrefix(i + 1)
		case ')':
			if len(t.opens) == 0 {
				return "", t.errAt("unbalanced parenthesis", i)
			}
			t.opens = t.opens[:len(t.opens)-1]
			t.out.WriteRune(c)
			t.canRep, t.lastRep = true, false
			i++
		case '|':
			t.out.WriteRune(c)
			t.canRep, t.lastRep = false, false
			i++
		case '*', '+', '?':
			i, err = t.quantifier(i, 1)
		case '{':
			if n := quantLen(t.src[i:]); n > 0 {
				i, err = t.quantifier(i, n)
			} else {
				t.out.WriteString(`\{`)
				t.canRep, t.lastRep = true, false
				i++
			}
		case '$':
			t.out.WriteString(`(?:\n)?\z`)
			t.canRep, t.lastRep = false, false
			i++
		case '^':
			t.out.WriteRune(c)
			t.canRep, t.lastRep = false, false
			i++
		default:
			t.out.WriteRune(c)
			t.canRep, t.lastRep = true, false
			i++
		}
		if err != nil {
			return "", err
		}
	}
	if n := len(t.opens); n > 0 {
		return "", t.errAt("missing ), unterminated subpattern", t.opens[n-1])
	}
	return t.out.String(), nil
}

// groupPrefix copies a "(?" construct header so its characters are not mistaken for quantifiers.
func (t *translator) groupPrefix(i int) int {
	if i+1 < len(t.src) && t.src[i] == '?' {
		t.out.WriteRune('?')
		i++
		if t.src[i] == 'P' && i+1 < len(t.src) && t.src[i+1] == '<' {
			t.out.WriteString("P<")
			return i + 2
		}
		for i < len(t.src) && strings.ContainsRune(":=!<>aiLmsux-", t.src[i]) {
			t.out.WriteRune(t.src[i])
			i++
			if t.src[i-1] == ':' || t.src[i-1] == '=' || t.src[i-1] == '!' {
				break
			}
		}
	}
	return i
}

// quantLen returns the length of a {m}, {m,}, {,n} or {m,n} quantifier at the start of s, or 0.
func quantLen(s []rune) int {
	i := 1
	digits := func() int {
		n := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			n++
		}
		return n
	}
	lo := digits()
	hasComma := false
	hi := 0
	if i < len(s) && s[i] == ',' {
		hasComma = true
		i++
		hi = digits()
	}
	if i >= len(s) || s[i] != '}' || (lo == 0 && hi == 0) || (lo == 0 && !hasComma) {
		return 0
	}
	return i + 1
}

func (t *translator) quantifier(i, n int) (int, error) {
	if !t.canRep {
		if t.lastRep {
			return i, t.errAt("multiple repeat", i)
		}
		return i, t.errAt("nothing to repeat", i)
	}
	q := string(t.src[i : i+n])
	if strings.HasPrefix(q, "{,") {
		q = "{0," + q[2:]
	}
	t.out.WriteString(q)
	i += n
	if i < len(t.src) && (t.src[i] == '?' || t.src[i] == '+') {
		if t.src[i] == '?' {
			t.out.WriteRune('?')
		}
		i++
	}
	t.canRep, t.lastRep = false, true
	return i, nil
}

// escape translates a backslash sequence outside a character class.
func (t *translator) escape(i int) (int, error) {
	if i+1 >= len(t.src) {
		return i, t.errAt("bad escape (end of pattern)", i)
	}
	c := t.src[i+1]
	t.canRep, t.lastRep = true, false
	switch c {
	case 'd':
		t.out.WriteString(`[` + uniDigit + `]`)
	case 'D':
		t.out.WriteString(`[^` + uniDigit + `]`)
	case 'w':
		t.out.WriteString(`[` + uniWord + `]`)
	case 'W':
		t.out.WriteString(`[^` + uniWord + `]`)
	case 's':
		t.out.WriteString(`[` + uniSpace + `]`)
	case 'S':
		t.out.WriteString(`[^` + uniSpace + `]`)
	case 'Z':
		t.out.WriteString(`\z`)
		t.canRep = false
	case 'A', 'B', 'b':
		t.out.WriteRune('\\')
		t.out.WriteRune(c)
		t.canRep = false
	default:
		return t.simpleEscape(i, false)
	}
	return i + 2, nil
}

// simpleEscape handles the escapes shared by both contexts; inClass restricts the valid set like Python does.
func (t *translator) simpleEscape(i int, inClass bool) (int, error) {
	c := t.src[i+1]
	switch {
	case c == 'u' || c == 'U':
		n := 4
		if c == 'U' {
			n = 8
		}
		if i+2+n > len(t.src) {
			return i, t.errAt(fmt.Sprintf("incomplete escape \\%c", c), i)
		}
		fmt.Fprintf(&t.out, `\x{%s}`, string(t.src[i+2:i+2+n]))
		return i + 2 + n, nil
	case c == 'b' && inClass:
		t.out.WriteString(`\x08`)
	case c < 128 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') && !strings.ContainsRune("afnrtvx", c):
		return i, t.errAt(fmt.Sprintf("bad escape \\%c", c), i)
	default:
		t.out.WriteRune('\\')
		t.out.WriteRune(c)
	}
	return i + 2, nil
}

// class translates a character class starting at src[i] == '['.
func (t *translator) class(i int) (int, error) {
	start := i
	t.out.WriteRune('[')
	i++
	if i < len(t.src) && t.src[i] == '^' {
		t.out.WriteRune('^')
		i++
	}
	if i < len(t.src) && t.src[i] == ']' {
		t.out.WriteString(`\]`)
		i++
	}
	for i < len(t.src) {
		c := t.src[i]
		switch c {
		case ']':
			t.out.WriteRune(']')
			t.canRep, t.lastRep = true, false
			return i + 1, nil
		case '[':
			t.out.WriteString(`\[`)
			i++
		case '\\':
			var err error
			if i, err = t.classEscape(i); err != nil {
				return i, err
			}
		default:
			t.out.WriteRune(c)
			i++
		}
	}
	return i, t.errAt("unterminated character set", start)
}

func (t *translator) classEscape(i int) (int, error) {
	if i+1 >= len(t.src) {
		return i, t.errAt("bad escape (end of pattern)", i)
	}
	switch c := t.src[i+1]; c {
	case 'd':
		t.out.WriteString(uniDigit)
	case 'w':
		t.out.WriteString(uniWord)
	case 's':
		t.out.WriteString(uniSpace)
	case 'D', 'W', 'S':
		t.out.WriteRune('\\')
		t.out.WriteRune(c)
	case 'A', 'B', 'Z':
		return i, t.errAt(fmt.Sprintf("bad escape \\%c", c), i)
	default:
		return t.simpleEscape(i, true)
	}
	return i + 2, nil
}
