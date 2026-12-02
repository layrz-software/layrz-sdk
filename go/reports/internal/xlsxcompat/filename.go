package xlsxcompat

import (
	"strings"
	"unicode/utf8"
)

// maxFilenameBytes is pathvalidate's default maximum filename length. It is
// measured in bytes of the filesystem encoding (UTF-8 here), not characters.
const maxFilenameBytes = 255

// windowsReservedNames are the names pathvalidate's "universal" platform
// refuses, compared case-insensitively against the part of the name before the
// first dot. The last six are COM and LPT followed by a superscript 1, 2 or 3.
var windowsReservedNames = map[string]struct{}{
	"CON": {}, "PRN": {}, "AUX": {}, "CLOCK$": {}, "NUL": {},
	"COM0": {}, "COM1": {}, "COM2": {}, "COM3": {}, "COM4": {},
	"COM5": {}, "COM6": {}, "COM7": {}, "COM8": {}, "COM9": {},
	"LPT0": {}, "LPT1": {}, "LPT2": {}, "LPT3": {}, "LPT4": {},
	"LPT5": {}, "LPT6": {}, "LPT7": {}, "LPT8": {}, "LPT9": {},
	"COM¹": {}, "COM²": {}, "COM³": {},
	"LPT¹": {}, "LPT²": {}, "LPT³": {},
}

// SanitizeFilename makes name safe to use as a file name on any platform, as
// pathvalidate.sanitize_filename (version 3.3.1, "universal" platform, default
// options) does. It is a minimal port of the cases that matter, not a full
// pathvalidate clone:
//
//   - an all-whitespace name gives "";
//   - ASCII control characters, "/", "\", ":", "*", "?", '"', "<", ">", "|" and
//     the whitespace controls \t \n \r \v \f are removed;
//   - the result is cut to 255 bytes of UTF-8, never inside a character;
//   - when the part of the name before the first dot is a Windows reserved
//     name (CON, NUL, COM1, ...), an underscore is appended to every
//     occurrence of that part;
//   - otherwise a name that starts with a space or ends with a space or a dot
//     is trimmed of leading and trailing spaces and then trailing dots, except
//     that "." and ".." are left alone.
//
// Non-ASCII characters are kept. The result can be empty, in which case the
// caller must provide its own name.
func SanitizeFilename(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}

	cleaned := strings.Map(func(r rune) rune {
		if isInvalidFilenameRune(r) {
			return -1
		}

		return r
	}, name)

	cleaned = truncateUTF8Bytes(cleaned, maxFilenameBytes)
	if strings.TrimSpace(cleaned) == "" {
		return ""
	}

	if root := filenameRoot(cleaned); isWindowsReserved(root) {
		return strings.ReplaceAll(cleaned, root, root+"_")
	}

	return trimWindowsFilename(cleaned)
}

// isInvalidFilenameRune reports whether r is removed by the universal
// platform: ASCII control characters (including DEL) and the characters
// reserved by Windows or POSIX path syntax.
func isInvalidFilenameRune(r rune) bool {
	if r < 0x20 || r == 0x7f {
		return true
	}

	return strings.ContainsRune(`/\:*?"<>|`, r)
}

// truncateUTF8Bytes cuts s to at most limit bytes without splitting a
// character, like encoding to bytes, slicing and decoding with errors ignored.
func truncateUTF8Bytes(s string, limit int) string {
	if len(s) <= limit {
		return s
	}

	end := limit
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}

	return s[:end]
}

// filenameRoot returns the part of name before its first dot. Names that start
// with a dot have an empty root, and "." and ".." or names that start with
// three or more dots are their own root.
func filenameRoot(name string) string {
	if name == "." || name == ".." || strings.HasPrefix(name, "...") {
		return name
	}

	root, _, _ := strings.Cut(name, ".")

	return root
}

// isWindowsReserved reports whether root, uppercased, is a reserved name.
func isWindowsReserved(root string) bool {
	_, ok := windowsReservedNames[strings.ToUpper(root)]

	return ok
}

// trimWindowsFilename removes the leading space, the trailing space and the
// trailing dots that Windows does not allow, leaving "." and ".." untouched.
func trimWindowsFilename(name string) string {
	if name == "." || name == ".." {
		return name
	}

	last, _ := utf8.DecodeLastRuneInString(name)
	first, _ := utf8.DecodeRuneInString(name)
	if first != ' ' && last != ' ' && last != '.' {
		return name
	}

	name = strings.Trim(name, " ")
	if name != "." && name != ".." {
		name = strings.TrimRight(name, " .")
	}

	return name
}
