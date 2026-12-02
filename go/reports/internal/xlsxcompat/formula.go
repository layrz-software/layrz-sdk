package xlsxcompat

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Formula is a string token prepared the way xlsxwriter prepares formulas.
type Formula struct {
	// Text is the formula body: no leading "{" or "=", no trailing "}", and
	// with "_xlfn." / "_xlfn._xlws." prefixes added to future functions.
	Text string
	// Array reports whether the formula is written as an array formula
	// (either "{=...}" or a dynamic array function).
	Array bool
	// Dynamic reports whether the formula uses a dynamic array function
	// (a future function of type 1 or 2). xlsxwriter writes these as
	// dynamic array formulas; a dynamic formula always has Array set.
	Dynamic bool
}

// PrepareFormula reproduces Worksheet._write_formula and _prepare_formula of
// xlsxwriter with use_future_functions disabled. token is the original
// string, including the leading "=" or the "{=" ... "}" wrapper.
func PrepareFormula(token string) Formula {
	dynamic := hasDynamicFunction(token)
	return Formula{
		Text:    prepareFormula(token),
		Array:   dynamic || (strings.HasPrefix(token, "{") && strings.HasSuffix(token, "}")),
		Dynamic: dynamic,
	}
}

// prepareFormula strips the array braces and the leading "=", then prefixes
// the future functions that require it.
func prepareFormula(formula string) string {
	formula = strings.TrimPrefix(formula, "{")
	formula = strings.TrimPrefix(formula, "=")
	formula = strings.TrimSuffix(formula, "}")

	// The formula is already expanded by the user.
	if strings.Contains(formula, "_xlfn.") {
		return formula
	}

	var b strings.Builder
	last := 0
	scanFormula(formula, func(start, end int, name string) bool {
		kind, ok := futureFunctions[name]
		if !ok || kind == futureStandard {
			return true
		}
		b.WriteString(formula[last:start])
		if kind == futureDynamicWS {
			b.WriteString("_xlfn._xlws.")
		} else {
			b.WriteString("_xlfn.")
		}
		b.WriteString(formula[start:end])
		last = end
		return true
	})
	b.WriteString(formula[last:])
	return b.String()
}

// hasDynamicFunction reports whether the formula calls a dynamic array
// function, ignoring string literals.
func hasDynamicFunction(formula string) bool {
	found := false
	scanFormula(formula, func(_, _ int, name string) bool {
		if futureFunctions[name] > futureStandard {
			found = true
			return false
		}
		return true
	})
	return found
}

// scanFormula emulates re.finditer of xlsxwriter's RE_FUNCTION_NAME,
// `"[^"]*"|\b([A-Z][A-Z0-9.]*)\(`. String literals are skipped. For every
// function-call match it calls fn with the byte range of the whole match
// (name plus the opening parenthesis) and the function name; fn returns
// false to stop the scan. The scan is written by hand because Python's \b is
// Unicode aware while Go's is ASCII only.
func scanFormula(s string, fn func(start, end int, name string) bool) {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '"':
			if j := strings.IndexByte(s[i+1:], '"'); j >= 0 {
				i += j + 2
				continue
			}
		case c >= 'A' && c <= 'Z' && !followsWordRune(s, i):
			j := i + 1
			for j < len(s) && isNameByte(s[j]) {
				j++
			}
			if j < len(s) && s[j] == '(' {
				if !fn(i, j+1, s[i:j]) {
					return
				}
				i = j + 1
				continue
			}
		}
		i++
	}
}

// isNameByte reports whether c may continue a function name: [A-Z0-9.].
func isNameByte(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.'
}

// followsWordRune reports whether the rune before byte offset i is a regex
// word character (letter, digit or underscore), which defeats a \b match.
func followsWordRune(s string, i int) bool {
	if i == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}
