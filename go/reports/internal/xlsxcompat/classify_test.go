package xlsxcompat

import (
	"strings"
	"testing"
)

// TestClassifyString covers Worksheet._write_token_as_string. Expected kinds
// come from running xlsxwriter 3.3.4 (cell type and hyperlink presence).
func TestClassifyString(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want TokenKind
	}{
		{"empty", "", KindBlank},
		{"formula", "=1+1", KindFormula},
		{"bare equals", "=", KindFormula},
		{"formula trailing brace", "=SUM(A1)}", KindFormula},
		{"array formula", "{=SUM(A1:A2)}", KindArrayFormula},
		{"empty array formula", "{=}", KindArrayFormula},
		{"array without closing brace", "{=SUM(A1)", KindString},
		{"array with trailing text", "{=SUM(A1:A2)}x", KindString},
		{"plain", "hello", KindString},
		{"http", "http://x.com/a b", KindURL},
		{"https", "https://x.com/p#frag", KindURL},
		{"ftp", "ftp://f.org", KindURL},
		{"ftps", "ftps://f.org", KindURL},
		{"bare scheme", "http://", KindURL},
		{"mailto", "mailto:a@b.c", KindURL},
		{"bare mailto", "mailto:", KindURL},
		{"internal", "internal:Sheet1!A1", KindURL},
		{"external", "external:C:/dir/f.xlsx", KindURL},
		{"file", "file://C:/dir/f.xlsx", KindURL},
		{"upper case scheme", "HTTP://upper.com", KindString},
		{"custom scheme", "foo://bar", KindString},
		{"single slash", "http:/x", KindString},
		{"file single slash", "file:/x", KindString},
		{"colon only", "a:b", KindString},
		{"mailto without colon", "mailto", KindString},
		{"not at start", "see http://x.com", KindString},
		{"leading space", " =1+1", KindString},
		{"long url", "https://x.com/" + strings.Repeat("a", 2100), KindURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyString(tt.in); got != tt.want {
				t.Errorf("ClassifyString(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// TestClassifyUTF16Len checks the UTF-16 length of ASCII, BMP and astral text.
func TestClassifyUTF16Len(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"é", 1},
		{"漢字", 2},
		{"😀", 2},
		{"x😀y", 4},
		{"\xff", 1},
	}
	for _, tt := range tests {
		if got := UTF16Len(tt.in); got != tt.want {
			t.Errorf("UTF16Len(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestClassifyTruncateString checks the 32767 unit limit against values
// observed from xlsxwriter's Worksheet.write (return code -2 on truncation).
func TestClassifyTruncateString(t *testing.T) {
	emoji := "😀"
	tests := []struct {
		name      string
		in        string
		wantUnits int
		wantRunes int
		wantTrunc bool
	}{
		{"short", "x😀y", 4, 3, false},
		{"exactly limit", strings.Repeat("a", 32767), 32767, 32767, false},
		{"one over", strings.Repeat("a", 32768), 32767, 32767, true},
		{"astral straddles limit", strings.Repeat("a", 32766) + emoji, 32766, 32766, true},
		{"astral ends at limit", strings.Repeat("a", 32765) + emoji, 32767, 32766, false},
		{"all astral over", strings.Repeat(emoji, 16384), 32766, 16383, true},
		{"astral then ascii at limit", strings.Repeat(emoji, 16383) + "a", 32767, 16384, false},
		{"astral then two ascii", strings.Repeat(emoji, 16383) + "aa", 32767, 16384, true},
		{"astral over by one char", strings.Repeat(emoji, 16384) + "a", 32766, 16383, true},
		{"cjk over", strings.Repeat("漢", 32768), 32767, 32767, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, trunc := TruncateString(tt.in)
			if trunc != tt.wantTrunc {
				t.Errorf("truncated = %v, want %v", trunc, tt.wantTrunc)
			}
			if u := UTF16Len(got); u != tt.wantUnits {
				t.Errorf("units = %d, want %d", u, tt.wantUnits)
			}
			if r := len([]rune(got)); r != tt.wantRunes {
				t.Errorf("runes = %d, want %d", r, tt.wantRunes)
			}
			if !tt.wantTrunc && got != tt.in {
				t.Error("untruncated string was modified")
			}
		})
	}
}
