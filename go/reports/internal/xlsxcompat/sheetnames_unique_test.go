package xlsxcompat

import (
	"slices"
	"strings"
	"testing"
)

// TestSheetNamesExamples asserts worked examples E1 to E10 of the shared
// sheet-naming rule verbatim. The Python implementation asserts the same table.
func TestSheetNamesExamples(t *testing.T) {
	astral := "\U00020000"

	tests := []struct {
		name  string
		pages []string
		want  []string
	}{
		{"E1", []string{"Trips", "Trips"}, []string{"Trips", "Trips_2"}},
		{"E2", []string{"Trips", "trips", "TRIPS"}, []string{"Trips", "trips_2", "TRIPS_3"}},
		{"E3", []string{"A", "A", "A_2"}, []string{"A", "A_2", "A_2_2"}},
		{"E4", []string{"***", "Sheet1"}, []string{"Sheet1", "Sheet1_2"}},
		{"E5", []string{"Ventas: Q1", "Ventas Q1"}, []string{"Ventas Q1", "Ventas Q1_2"}},
		{
			"E6",
			[]string{"Resumen mensual 2024 enero", "Resumen mensual 2024 febrero"},
			[]string{"Resumen mensual 2024", "Resumen mensual 2024_2"},
		},
		{
			"E7",
			[]string{strings.Repeat(astral, 20), strings.Repeat(astral, 20)},
			[]string{strings.Repeat(astral, 15), strings.Repeat(astral, 14) + "_2"},
		},
		{"E8", []string{"İ", "i"}, []string{"İ", "i"}},
		{"E9", []string{"Straße", "STRASSE"}, []string{"Straße", "STRASSE"}},
		{
			"E10",
			[]string{"Página ñ #1: abcdefghijklmnopqrstuv"},
			[]string{"Página ñ 1 abcdefg"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SheetNames(tc.pages)
			if !slices.Equal(got, tc.want) {
				t.Errorf("SheetNames(%q) = %q, want %q", tc.pages, got, tc.want)
			}
			for _, n := range got {
				if UTF16Len(n) > maxSheetNameUnits {
					t.Errorf("%q is %d UTF-16 units, over the limit", n, UTF16Len(n))
				}
			}
		})
	}
}

// TestSheetNamesE7Units pins the UTF-16 lengths stated in example E7.
func TestSheetNamesE7Units(t *testing.T) {
	page := strings.Repeat("\U00020000", 20)
	got := SheetNames([]string{page, page})
	for i, want := range []int{30, 30} {
		if n := UTF16Len(got[i]); n != want {
			t.Errorf("sheet %d has %d UTF-16 units, want %d", i, n, want)
		}
	}
}

// TestSheetNamesEdges covers behaviour the worked examples do not reach.
func TestSheetNamesEdges(t *testing.T) {
	t.Run("no pages", func(t *testing.T) {
		if got := SheetNames(nil); len(got) != 0 {
			t.Errorf("SheetNames(nil) = %q, want empty", got)
		}
	})

	t.Run("empty names use their position", func(t *testing.T) {
		got := SheetNames([]string{"ok", "***", ""})
		want := []string{"ok", "Sheet2", "Sheet3"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("suffix checked against all earlier names", func(t *testing.T) {
		got := SheetNames([]string{"A_2", "A", "A"})
		want := []string{"A_2", "A", "A_3"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("many duplicates count up", func(t *testing.T) {
		got := SheetNames([]string{"X", "X", "X", "X"})
		want := []string{"X", "X_2", "X_3", "X_4"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("two digit suffix on a full-length name", func(t *testing.T) {
		page := strings.Repeat("a", 20)
		pages := make([]string, 11)
		for i := range pages {
			pages[i] = page
		}
		got := SheetNames(pages)
		if last := got[len(got)-1]; last != page+"_11" {
			t.Errorf("last = %q, want %q", last, page+"_11")
		}
	})
}

// TestFitSheetName checks trimming by UTF-16 units, one code point at a time.
func TestFitSheetName(t *testing.T) {
	astral := "\U00020000"
	tests := []struct {
		name, base, suffix, want string
	}{
		{"fits", "abc", "", "abc"},
		{"fits with suffix", "abc", "_2", "abc_2"},
		{"astral odd boundary", strings.Repeat(astral, 16), "", strings.Repeat(astral, 15)},
		{"astral with suffix", strings.Repeat(astral, 15), "_2", strings.Repeat(astral, 14) + "_2"},
		{"bmp exactly 31", strings.Repeat("a", 31), "", strings.Repeat("a", 31)},
		{"bmp 31 plus suffix", strings.Repeat("a", 31), "_2", strings.Repeat("a", 29) + "_2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fitSheetName(tc.base, tc.suffix); got != tc.want {
				t.Errorf("fitSheetName(%q, %q) = %q, want %q", tc.base, tc.suffix, got, tc.want)
			}
		})
	}
}
