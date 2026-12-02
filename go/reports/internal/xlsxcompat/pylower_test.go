package xlsxcompat

import "testing"

// TestPyLower checks the Python str.lower() special cases and the ordinary
// mappings.
func TestPyLower(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"ascii", "Trips", "trips"},
		{"dotted capital I", "İ", "i̇"},
		{"dotted capital I in word", "İSTANBUL", "i̇stanbul"},
		{"sharp s is not folded", "Straße", "straße"},
		{"capital sharp s upper-case form", "STRASSE", "strasse"},
		{"accents", "PÁGINA Ñ", "página ñ"},
		{"empty", "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := PyLower(tc.in); got != tc.want {
				t.Errorf("PyLower(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}

	if PyLower("İ") == PyLower("i") {
		t.Error("U+0130 must not collide with i")
	}
	if PyLower("Straße") == PyLower("STRASSE") {
		t.Error("sharp s must not equal SS: no casefold")
	}
}
