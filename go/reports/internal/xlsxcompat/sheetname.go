package xlsxcompat

import "unicode"

// sheetNameRuneLimit is the number of code points of a page name that are
// considered before sanitising.
const sheetNameRuneLimit = 20

// SanitizeSheetName applies the per-name part of the report sheet-naming rule:
// it keeps the first 20 code points of pageName and then drops every character
// that is not a letter, a number, a space, an underscore or a hyphen.
//
// unicode.IsLetter || unicode.IsNumber is the Go equivalent of Python's
// str.isalnum for every code point assigned in Unicode 16. The result may be
// empty, and it is not checked against Excel's length or uniqueness limits;
// SheetNames does that.
func SanitizeSheetName(pageName string) string {
	kept := make([]rune, 0, sheetNameRuneLimit)
	count := 0
	for _, r := range pageName {
		if count == sheetNameRuneLimit {
			break
		}
		count++

		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == ' ' || r == '_' || r == '-' {
			kept = append(kept, r)
		}
	}

	return string(kept)
}
