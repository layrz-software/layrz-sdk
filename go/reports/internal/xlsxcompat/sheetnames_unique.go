package xlsxcompat

import "strconv"

// maxSheetNameUnits is Excel's limit for a sheet name, in UTF-16 code units.
const maxSheetNameUnits = 31

// SheetNames computes the worksheet name of every page, in order, following
// the shared Go and Python sheet-naming rule:
//
//  1. base is SanitizeSheetName(page name).
//  2. An empty base becomes "Sheet" plus the 1-based page position.
//  3. The candidate is base fitted to 31 UTF-16 units. While its PyLower form
//     is already taken, the candidate becomes base plus "_2", "_3", ... where
//     the base is shortened as needed so the whole name still fits.
//  4. The chosen candidate is recorded as taken, case-insensitively, so later
//     pages are also checked against suffixed names of earlier pages.
//
// Comparison uses PyLower and never casefolds, like xlsxwriter. The result has
// one entry per page name; zero pages give an empty slice.
func SheetNames(pageNames []string) []string {
	names := make([]string, 0, len(pageNames))
	taken := make(map[string]struct{}, len(pageNames))

	for i, pageName := range pageNames {
		base := SanitizeSheetName(pageName)
		if base == "" {
			base = "Sheet" + strconv.Itoa(i+1)
		}

		candidate := fitSheetName(base, "")
		for n := 2; ; n++ {
			if _, used := taken[PyLower(candidate)]; !used {
				break
			}
			candidate = fitSheetName(base, "_"+strconv.Itoa(n))
		}

		taken[PyLower(candidate)] = struct{}{}
		names = append(names, candidate)
	}

	return names
}

// fitSheetName drops trailing code points from base until base plus suffix is
// at most 31 UTF-16 units long, then returns base plus suffix. The suffix is
// ASCII, so its length in units equals its length in bytes.
func fitSheetName(base, suffix string) string {
	runes := []rune(base)
	for len(runes) > 0 && UTF16Len(string(runes))+len(suffix) > maxSheetNameUnits {
		runes = runes[:len(runes)-1]
	}

	return string(runes) + suffix
}
