package xlsxcompat

import (
	"errors"
	"strings"
	"testing"
)

// TestParseURL compares against xlsxwriter 3.3.4 Url objects built by
// Worksheet.write: Target is Url._target() for external links and the
// location for internal links.
func TestParseURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want URL
	}{
		{"space escaped", "http://x.com/a b", URL{Target: "http://x.com/a%20b", Text: "http://x.com/a b"}},
		{"fragment", "https://x.com/p#frag", URL{Target: "https://x.com/p", Anchor: "frag", Text: "https://x.com/p#frag"}},
		{"second hash stays in anchor", "http://x.com/a#b c#d", URL{Target: "http://x.com/a", Anchor: "b c#d", Text: "http://x.com/a#b c#d"}},
		{"mailto", "mailto:a@b.c", URL{Target: "mailto:a@b.c", Text: "a@b.c"}},
		{"mailto keeps hash", "mailto:a@b.c?subject=a b#x", URL{Target: "mailto:a@b.c?subject=a%20b#x", Text: "a@b.c?subject=a b#x"}},
		{"bare mailto", "mailto:", URL{Target: "mailto:", Text: ""}},
		{"internal", "internal:Sheet1!A1", URL{Type: LinkLocation, Target: "Sheet1!A1", Text: "Sheet1!A1"}},
		{"internal quoted range", "internal:'My Sheet'!A1:B2", URL{Type: LinkLocation, Target: "'My Sheet'!A1:B2", Text: "'My Sheet'!A1:B2"}},
		{"bare internal", "internal:", URL{Type: LinkLocation}},
		{"ftp", "ftp://f.org", URL{Target: "ftp://f.org", Text: "ftp://f.org"}},
		{"ftps escaped", "ftps://f.org/x y", URL{Target: "ftps://f.org/x%20y", Text: "ftps://f.org/x y"}},
		{"bare scheme", "http://", URL{Target: "http://", Text: "http://"}},
		{"already escaped is untouched", "http://x.com/a%20b c", URL{Target: "http://x.com/a%20b c", Text: "http://x.com/a%20b c"}},
		{
			"all escapes",
			"http://x.com/[a]^`{}<>\"%",
			URL{Target: "http://x.com/%5ba%5d%5e%60%7b%7d%3c%3e%22%25", Text: "http://x.com/[a]^`{}<>\"%"},
		},
		{"external absolute", "external:C:/dir/f.xlsx", URL{Target: `file:///C:\dir\f.xlsx`, Text: `C:\dir\f.xlsx`}},
		{"external relative with anchor", "external:dir/f.xlsx#Sheet1!A1", URL{Target: `dir\f.xlsx`, Anchor: "Sheet1!A1", Text: `dir\f.xlsx#Sheet1!A1`}},
		{"external dot prefix", "external:./dir/f.xlsx", URL{Target: `dir\f.xlsx`, Text: `.\dir\f.xlsx`}},
		{"file absolute", "file://C:/dir/f.xlsx", URL{Target: `file:///C:\dir\f.xlsx`, Text: `C:\dir\f.xlsx`}},
		{"file triple slash escaped", "file:///C:/x y.txt", URL{Target: `file:///C:\x%20y.txt`, Text: `C:\x y.txt`}},
		{"file relative", "file://server/share/f.txt", URL{Target: `server\share\f.txt`, Text: `server\share\f.txt`}},
		{"file relative anchor", "file://rel/file.txt#a b", URL{Target: `rel\file.txt`, Anchor: "a b", Text: `rel\file.txt#a b`}},
		{"file dot prefix anchor", "file://./a#b", URL{Target: `a`, Anchor: "b", Text: `.\a#b`}},
		{"file digit path", "file://1", URL{Target: "1", Text: "1"}},
		{"file two letters is relative", "file://ab", URL{Target: "ab", Text: "ab"}},
		{"file drive without slash", "file://a:b", URL{Target: "file:///a:b", Text: "a:b"}},
		{"file unicode drive", "file://é:b", URL{Target: "file:///é:b", Text: "é:b"}},
		{"external only replaced once in path", "file://x/external:y", URL{Target: `x\y`, Text: `x\y`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.in)
			if err != nil {
				t.Fatalf("ParseURL(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("ParseURL(%q)\n got  %+v\n want %+v", tt.in, got, tt.want)
			}
		})
	}
}

// TestParseURLLimits checks the 2079 unit limit on the link and the anchor.
func TestParseURLLimits(t *testing.T) {
	longLink := func(units int) string { return "http://" + strings.Repeat("a", units-7) }

	tests := []struct {
		name    string
		in      string
		wantErr error
	}{
		{"2100 chars", "https://x.com/" + strings.Repeat("a", 2086), ErrURLTooLong},
		{"link at limit", longLink(2079), nil},
		{"link over limit", longLink(2080), ErrURLTooLong},
		{"anchor at limit", "http://x#" + strings.Repeat("a", 2079), nil},
		{"anchor over limit", "http://x#" + strings.Repeat("a", 2080), ErrURLTooLong},
		{"long anchor does not count for link", longLink(2079) + "#" + strings.Repeat("b", 2079), nil},
		{"astral at limit", "http://" + strings.Repeat("😀", 1036), nil},
		{"astral over limit", "http://" + strings.Repeat("😀", 1037), ErrURLTooLong},
		{"internal over limit", "internal:" + strings.Repeat("a", 2080), ErrURLTooLong},
		{"mailto hash split counts", "mailto:" + strings.Repeat("a", 2073) + "#" + strings.Repeat("b", 2080), ErrURLTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseURL(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestParseURLInvalid covers the inputs on which xlsxwriter raises
// (IndexError for degenerate file paths, ValueError for unknown types).
func TestParseURLInvalid(t *testing.T) {
	for _, in := range []string{"file://", "file://a", "external:", "external:a", "external:file://x", "a:b", "plain"} {
		if _, err := ParseURL(in); !errors.Is(err, ErrURLInvalid) {
			t.Errorf("ParseURL(%q) error = %v, want ErrURLInvalid", in, err)
		}
	}
}
