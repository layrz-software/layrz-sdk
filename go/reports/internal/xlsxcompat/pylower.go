package xlsxcompat

import "strings"

// PyLower reproduces Python's str.lower().
//
// Go's strings.ToLower maps every rune one to one, while Python also applies
// the unconditional multi-character mapping of U+0130 (LATIN CAPITAL LETTER I
// WITH DOT ABOVE) to "i" followed by U+0307. That is the only systematic
// difference between the two for code points assigned in Unicode 16, so it is
// handled before delegating to strings.ToLower. It deliberately is not
// casefolding: "ß" stays "ß".
func PyLower(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "İ", "i̇"))
}
