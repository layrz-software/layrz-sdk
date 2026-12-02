package xlsxcompat

import (
	"strings"
	"testing"
)

// TestSanitizeSheetName covers truncation to 20 code points and the character
// filter.
func TestSanitizeSheetName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"accents, hash and colon", "Página ñ #1: abcdefghijklmnopqrstuv", "Página ñ 1 abcdefg"},
		{"all stripped", "***", ""},
		{"empty", "", ""},
		{"keeps separators", "a b_c-d", "a b_c-d"},
		{"keeps digits and CJK", "日本語123", "日本語123"},
		{"strips parentheses", "Trips (2)", "Trips 2"},
		{"truncates before filtering", "###################ab", "a"},
		{"20 code points exactly", strings.Repeat("a", 25), strings.Repeat("a", 20)},
		{"astral letters count as one", strings.Repeat("\U00020000", 25), strings.Repeat("\U00020000", 20)},
		{"strips emoji", "ok \U0001F600", "ok "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeSheetName(tc.in); got != tc.want {
				t.Errorf("SanitizeSheetName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
