package xlsxcompat

import "testing"

// TestColumnWidth checks the conversion against values probed from xlsxwriter
// 3.3.4 (the width it writes to the <col> element).
func TestColumnWidth(t *testing.T) {
	tests := []struct {
		name  string
		chars float64
		want  float64
	}{
		{"probe 4.8", 4.8, 5.5703125},
		{"probe 3.6", 3.6, 4.28515625},
		{"probe 21.6", 21.6, 22.28515625},
		{"probe 22.8", 22.8, 23.5703125},
		{"zero", 0, 0},
		{"below one", 0.5, 0.85546875},
		{"just below one", 0.99, 1.7109375},
		{"exactly one", 1, 1.7109375},
		{"default width", 8.43, 9.140625},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ColumnWidth(tc.chars); got != tc.want {
				t.Errorf("ColumnWidth(%v) = %v, want %v", tc.chars, got, tc.want)
			}
		})
	}
}

// TestFloorDiv checks floor semantics for negative numerators, like Python's //.
func TestFloorDiv(t *testing.T) {
	tests := []struct{ a, b, want int }{
		{7, 7, 1}, {8, 7, 1}, {0, 7, 0}, {-1, 7, -1}, {-7, 7, -1}, {-8, 7, -2},
	}
	for _, tc := range tests {
		if got := floorDiv(tc.a, tc.b); got != tc.want {
			t.Errorf("floorDiv(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
