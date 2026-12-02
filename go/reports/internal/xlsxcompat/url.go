package xlsxcompat

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxParsedURLUnits is the limit xlsxwriter's Url class enforces on the
// parsed link and anchor (Url.MAX_URL_LEN).
const maxParsedURLUnits = 2080

var (
	// ErrURLTooLong is returned when the link part or the anchor part of a
	// URL is longer than MaxURLLength UTF-16 code units. xlsxwriter ignores
	// such a URL with a warning and leaves the cell completely empty.
	ErrURLTooLong = errors.New("xlsxcompat: URL link or anchor exceeds Excel's maximum length")

	// ErrURLInvalid is returned when the token cannot be parsed as a URL
	// (xlsxwriter raises ValueError or IndexError for these inputs).
	ErrURLInvalid = errors.New("xlsxcompat: invalid URL")
)

// LinkType distinguishes how a hyperlink is stored in the workbook.
type LinkType int

const (
	// LinkExternal is a link stored as an external relationship (web URLs,
	// mail addresses and file links).
	LinkExternal LinkType = iota
	// LinkLocation is a link to a location inside the workbook
	// ("internal:Sheet1!A1").
	LinkLocation
)

// URL is a parsed xlsxwriter hyperlink.
type URL struct {
	// Type tells whether Target is an external target or a workbook
	// location.
	Type LinkType
	// Target is the escaped relationship target for LinkExternal links, and
	// the unescaped workbook location (for example "Sheet1!A1") for
	// LinkLocation links.
	Target string
	// Anchor is the part after the first "#" of an external link
	// (xlsxwriter's "location" attribute), unescaped. It is empty for
	// LinkLocation links, whose location is held in Target.
	Anchor string
	// Text is the text written in the cell.
	Text string
}

// reEscaped matches a URL that already looks percent-escaped.
var reEscaped = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

// urlEscaper reproduces the replacements of Url._escape_url, in order.
var urlEscaper = strings.NewReplacer(
	"%", "%25",
	`"`, "%22",
	" ", "%20",
	"<", "%3c",
	">", "%3e",
	"[", "%5b",
	"]", "%5d",
	"^", "%5e",
	"`", "%60",
	"{", "%7b",
	"}", "%7d",
)

// ParseURL reproduces Worksheet._write_url and Url._parse_url of xlsxwriter
// for a string token that ClassifyString reported as KindURL. It returns
// ErrURLTooLong when the link or the anchor (split on the first "#") is
// longer than MaxURLLength UTF-16 code units.
func ParseURL(token string) (URL, error) {
	link, anchor, _ := strings.Cut(token, "#")
	if UTF16Len(link) > MaxURLLength || UTF16Len(anchor) > MaxURLLength {
		return URL{}, ErrURLTooLong
	}

	u, link, err := parseLink(token)
	if err != nil {
		return URL{}, err
	}
	if UTF16Len(link) > maxParsedURLUnits || UTF16Len(u.Anchor) > maxParsedURLUnits {
		return URL{}, ErrURLTooLong
	}
	return u, nil
}

// parseLink classifies the token like Url._parse_url and returns the URL
// together with the (unescaped) link that xlsxwriter length-checks.
func parseLink(token string) (URL, string, error) {
	switch {
	case strings.HasPrefix(token, "mailto:"):
		u := URL{Target: escapeURL(token), Text: strings.Replace(token, "mailto:", "", 1)}
		return u, token, nil

	case strings.HasPrefix(token, "internal:"):
		loc := strings.Replace(token, "internal:", "", 1)
		return URL{Type: LinkLocation, Target: loc, Text: loc}, loc, nil

	case strings.HasPrefix(token, "file://") || strings.HasPrefix(token, "external:"):
		return parseFileLink(token)

	case strings.Contains(token, "://"):
		link, anchor, _ := strings.Cut(token, "#")
		u := URL{Target: escapeURL(link), Anchor: anchor, Text: token}
		return u, link, nil
	}
	return URL{}, "", fmt.Errorf("%w: unknown URL type: %s", ErrURLInvalid, token)
}

// parseFileLink handles "file://" and the legacy "external:" links, which
// use backslash paths and may be relative or absolute.
func parseFileLink(token string) (URL, string, error) {
	fileURL := strings.Replace(token, "external:", "file:///", 1)
	path := strings.Replace(fileURL, "file:///", "", 1)
	path = strings.Replace(path, "file://", "", 1)
	path = strings.ReplaceAll(path, "/", `\`)

	relative, err := isRelativePath(path)
	if err != nil {
		return URL{}, "", err
	}
	link := path
	if !relative {
		link = "file:///" + path
	}

	link, anchor, _ := strings.Cut(link, "#")

	// The relationship link is the escaped link without the anchor; a
	// ".\dir\file" prefix is reduced to "dir\file". Excel additionally
	// escapes "#" in file targets.
	rel := strings.TrimPrefix(escapeURL(link), `.\`)
	rel = strings.ReplaceAll(rel, "#", "%23")

	return URL{Target: rel, Anchor: anchor, Text: path}, link, nil
}

// isRelativePath reproduces Url._is_relative_path. Python indexes the first
// two characters unconditionally, so an empty path, or a one-letter path,
// raises IndexError there; here that is reported as ErrURLInvalid.
func isRelativePath(p string) (bool, error) {
	if p == "" {
		return false, fmt.Errorf("%w: empty file path", ErrURLInvalid)
	}
	if strings.HasPrefix(p, `\\`) {
		return false, nil
	}
	first, size := utf8.DecodeRuneInString(p)
	if !unicode.IsLetter(first) {
		return true, nil
	}
	rest := p[size:]
	if rest == "" {
		return false, fmt.Errorf("%w: file path too short: %s", ErrURLInvalid, p)
	}
	return !strings.HasPrefix(rest, ":"), nil
}

// escapeURL reproduces Url._escape_url: a string that already contains a
// percent-escape is returned unchanged, otherwise the characters Excel
// rejects are percent-escaped with lowercase hexadecimal digits.
func escapeURL(s string) string {
	if reEscaped.MatchString(s) {
		return s
	}
	return urlEscaper.Replace(s)
}
