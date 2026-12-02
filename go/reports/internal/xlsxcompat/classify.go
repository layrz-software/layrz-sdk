package xlsxcompat

import "strings"

const (
	// MaxStringUnits is the maximum length of a cell string, in UTF-16 code
	// units (xlsxwriter's xls_strmax).
	MaxStringUnits = 32767

	// MaxURLLength is the maximum length, in UTF-16 code units, of the link
	// part and of the anchor part of a URL (xlsxwriter's max_url_length).
	MaxURLLength = 2079
)

// TokenKind is the way xlsxwriter's Worksheet.write() treats a string token.
type TokenKind int

const (
	// KindString is a plain string cell.
	KindString TokenKind = iota
	// KindBlank is the empty string, written as a blank (formatted) cell.
	KindBlank
	// KindFormula is a string starting with "=", written as a formula.
	KindFormula
	// KindArrayFormula is a string of the form "{=...}", written as an
	// array formula.
	KindArrayFormula
	// KindURL is a string with a recognised URL scheme, written as a
	// hyperlink.
	KindURL
)

// urlPrefixes are the prefixes that make xlsxwriter treat a string as a URL.
// The match is anchored at the start and is case-sensitive.
var urlPrefixes = []string{
	"ftp://", "ftps://", "http://", "https://",
	"mailto:",
	"internal:", "external:",
	"file://",
}

// ClassifyString reproduces Worksheet._write_token_as_string of xlsxwriter
// with strings_to_formulas and strings_to_urls enabled and
// strings_to_numbers disabled. The checks run in this order: empty string,
// formula, array formula, URL, plain string.
func ClassifyString(s string) TokenKind {
	switch {
	case s == "":
		return KindBlank
	case strings.HasPrefix(s, "="):
		return KindFormula
	case strings.HasPrefix(s, "{=") && strings.HasSuffix(s, "}"):
		return KindArrayFormula
	case strings.Contains(s, ":") && hasURLPrefix(s):
		return KindURL
	default:
		return KindString
	}
}

// hasURLPrefix reports whether s starts with one of the URL schemes that
// xlsxwriter converts into hyperlinks.
func hasURLPrefix(s string) bool {
	for _, p := range urlPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// UTF16Len returns the length of s in UTF-16 code units, the unit Excel uses
// for its string limits. Characters above U+FFFF count as two units. Invalid
// UTF-8 bytes count as one unit each (they decode to U+FFFD).
func UTF16Len(s string) int {
	n := 0
	for _, r := range s {
		n += runeUnits(r)
	}
	return n
}

// runeUnits returns the number of UTF-16 code units needed for r.
func runeUnits(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

// TruncateString limits s to MaxStringUnits UTF-16 code units without
// splitting a character above U+FFFF, like xlsxwriter's _write_string. The
// boolean reports whether s was truncated.
func TruncateString(s string) (string, bool) {
	units := 0
	for i, r := range s {
		units += runeUnits(r)
		if units > MaxStringUnits {
			return s[:i], true
		}
	}
	return s, false
}
