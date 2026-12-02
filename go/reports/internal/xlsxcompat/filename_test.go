package xlsxcompat

import (
	"strings"
	"testing"
)

// TestSanitizeFilename asserts values probed from pathvalidate 3.3.1
// (sanitize_filename, default "universal" platform).
func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"illegal characters", `a/b:c*d?"e<f>g|h`, "abcdefgh"},
		{"reserved CON", "CON", "CON_"},
		{"reserved lower case", "con", "con_"},
		{"reserved with extension", "con.txt", "con_.txt"},
		{"reserved repeated", "CON.CON", "CON_.CON_"},
		{"reserved LPT1", "LPT1", "LPT1_"},
		{"reserved superscript", "COM¹", "COM¹_"},
		{"reserved multi dot", "nul.tar.gz", "nul_.tar.gz"},
		{"reserved CLOCK$", "CLOCK$", "CLOCK$_"},
		{"reserved then trailing dot kept", "CON.", "CON_."},
		{"not reserved leading dot", ".CON", ".CON"},
		{"not reserved with space", "CON .txt", "CON .txt"},
		{"trailing dot and spaces", " trailing. ", "trailing"},
		{"tab and newline", "tab\tnl\n", "tabnl"},
		{"hidden file", ".hidden", ".hidden"},
		{"empty", "", ""},
		{"blank", "   ", ""},
		{"unicode kept", "Mi Repórte/ä:*", "Mi Repórteä"},
		{"control characters", "x\x00y", "xy"},
		{"only control character", "\x1c", ""},
		{"space and NUL", " \x00", ""},
		{"dots only", "...", ""},
		{"double dot", "..", ".."},
		{"single dot", ".", "."},
		{"space dot", " .", "."},
		{"dot space dot", "a. .", "a"},
		{"trailing space", "a ", "a"},
		{"leading spaces", "  a", "a"},
		{"reserved trailing space", "aux ", "aux"},
		{"date name", "report 2024-01-01 .", "report 2024-01-01"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeFilename(tc.in); got != tc.want {
				t.Errorf("SanitizeFilename(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestSanitizeFilenameTruncation checks that the 255 limit counts UTF-8 bytes,
// as pathvalidate does, and never splits a character.
func TestSanitizeFilenameTruncation(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		wantBytes int
		wantRunes int
	}{
		{"ascii 300", strings.Repeat("x", 300), 255, 255},
		{"two byte 200", strings.Repeat("é", 200), 254, 127},
		{"254 ascii plus two byte", strings.Repeat("a", 254) + "é", 254, 254},
		{"253 ascii plus two byte", strings.Repeat("a", 253) + "é", 255, 254},
		{"exactly 255 ascii", strings.Repeat("a", 255), 255, 255},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeFilename(tc.in)
			if len(got) != tc.wantBytes || len([]rune(got)) != tc.wantRunes {
				t.Errorf("got %d bytes / %d runes, want %d / %d",
					len(got), len([]rune(got)), tc.wantBytes, tc.wantRunes)
			}
		})
	}

	t.Run("trailing space after the cut is trimmed", func(t *testing.T) {
		in := strings.Repeat("é", 127) + "aa "
		want := strings.Repeat("é", 127) + "a"
		if got := SanitizeFilename(in); got != want {
			t.Errorf("got %d bytes, want %d bytes", len(got), len(want))
		}
	})
}
