package reports

import (
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// fitSheet writes a custom page whose builder sets the given cells and returns its column widths.
func fitSheet(t *testing.T, build func(f *excelize.File, sheet string) error) (*excelize.File, string) {
	t.Helper()

	page := &CustomReportPage{Name: "Fit", Builder: build}
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	return xlsxwOpen(t, data), "Fit"
}

// fitWidth returns the width of a column.
func fitWidth(t *testing.T, f *excelize.File, sheet, col string) float64 {
	t.Helper()

	w, err := f.GetColWidth(sheet, col)
	if err != nil {
		t.Fatal(err)
	}

	return w
}

func TestPixelWidthFollowsXlsxwriterTable(t *testing.T) {
	cases := map[string]int{"": 0, "abc": 21, "Layrz": 6 + 7 + 7 + 5 + 6, "a b": 18, "é": 8, "1.5": 18, "~": 7}
	for in, want := range cases {
		if got := pixelWidth(in); got != want {
			t.Errorf("pixelWidth(%q) = %d, want %d", in, got, want)
		}
	}

	if got := textPixelWidth("ab\nabcd"); got != pixelWidth("abcd") {
		t.Errorf("multi-line width = %d, want the widest line", got)
	}
}

func TestColumnWidthConversion(t *testing.T) {
	// 252 pixels of text + 7 padding = 259 pixels = 37.0 characters, the value xlsxwriter writes.
	if w, ok := columnWidth(252); !ok || w != 37.0 {
		t.Errorf("columnWidth(252) = %v, %v, want 37", w, ok)
	}

	if w, ok := columnWidth(54); !ok || w != 8.7109375 {
		t.Errorf("columnWidth(54) = %v, %v, want 8.7109375", w, ok)
	}

	if _, ok := columnWidth(0); ok {
		t.Error("an empty column must get no width")
	}

	// 57 pixels of text + 7 padding = 64 pixels, the default width: xlsxwriter still stores it.
	if w, ok := columnWidth(57); !ok || w != 9.140625 {
		t.Errorf("columnWidth(57) = %v, %v, want 9.140625", w, ok)
	}

	if w, _ := columnWidth(100000); w > 255 {
		t.Errorf("width %v exceeds 255", w)
	}
}

func TestCustomPageMergedTitleCountsForFirstColumnOnly(t *testing.T) {
	f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error {
		if err := f.SetCellStr(sheet, "A1", "A very long merged title spanning three columns"); err != nil {
			return err
		}

		if err := f.MergeCell(sheet, "A1", "C1"); err != nil {
			return err
		}

		for axis, v := range map[string]string{"A2": "x", "B2": "y", "C2": "z", "B3": "ab"} {
			if err := f.SetCellStr(sheet, axis, v); err != nil {
				return err
			}
		}

		return nil
	})

	a, b, c := fitWidth(t, f, sheet, "A"), fitWidth(t, f, sheet, "B"), fitWidth(t, f, sheet, "C")
	if a < 30 {
		t.Errorf("A = %v, want it sized by the merged title", a)
	}

	// "y"/"ab" are 7 and 15 pixels wide: 15+7 = 22 pixels, below the 64 pixel default, so a custom width is written.
	if want, _ := columnWidth(pixelWidth("ab")); b != want {
		t.Errorf("B = %v, want %v from its own cells", b, want)
	}

	if c >= a || b >= a {
		t.Errorf("widths A=%v B=%v C=%v: B and C must not inherit the title width", a, b, c)
	}
}

func TestCustomPageWithoutMerges(t *testing.T) {
	f, sheet := fitSheet(t, xlsxwFill)

	a, b := fitWidth(t, f, sheet, "A"), fitWidth(t, f, sheet, "B")

	wantA, _ := columnWidth(pixelWidth("short"))
	wantB, _ := columnWidth(pixelWidth("a considerably longer piece of text"))

	if a != wantA || b != wantB {
		t.Errorf("widths A=%v B=%v, want %v and %v", a, b, wantA, wantB)
	}
}

func TestCustomPageVerticalMerge(t *testing.T) {
	f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error {
		if err := f.SetCellStr(sheet, "A1", "tall merged text in the first column"); err != nil {
			return err
		}

		if err := f.MergeCell(sheet, "A1", "A3"); err != nil {
			return err
		}

		return f.SetCellStr(sheet, "B1", "b")
	})

	want, _ := columnWidth(pixelWidth("tall merged text in the first column"))
	if got := fitWidth(t, f, sheet, "A"); got != want {
		t.Errorf("A = %v, want %v", got, want)
	}

	// The merged text is counted once, for A, and never for the rows below it.
	if b := fitWidth(t, f, sheet, "B"); b >= want {
		t.Errorf("B = %v, want a narrow column", b)
	}
}

func TestCustomPageNumbersAndBooleans(t *testing.T) {
	f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error {
		if err := f.SetCellInt(sheet, "A1", 1234567890); err != nil {
			return err
		}

		return f.SetCellBool(sheet, "B1", false)
	})

	if want, _ := columnWidth(7 * len("1234567890")); fitWidth(t, f, sheet, "A") != want {
		t.Errorf("A = %v, want %v", fitWidth(t, f, sheet, "A"), want)
	}

	if want, _ := columnWidth(fitFalseWidth); fitWidth(t, f, sheet, "B") != want {
		t.Errorf("B = %v, want %v", fitWidth(t, f, sheet, "B"), want)
	}
}

func TestCustomPageEmptySheetHasNoWidths(t *testing.T) {
	f, sheet := fitSheet(t, func(*excelize.File, string) error { return nil })

	cols, err := f.GetCols(sheet)
	if err != nil || len(cols) != 0 {
		t.Errorf("cols = %v, %v, want none", cols, err)
	}
}

func TestCustomPageWidthNeverExceeds255(t *testing.T) {
	f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error {
		return f.SetCellStr(sheet, "A1", strings.Repeat("W", 1000))
	})

	if w := fitWidth(t, f, sheet, "A"); w > 255 || w < 255 {
		t.Errorf("A = %v, want exactly the 255 cap", w)
	}
}

func TestCustomPageDefaultSizedColumnKeepsItsWidth(t *testing.T) {
	f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error {
		return f.SetCellStr(sheet, "F1", "aaaaallH!")
	})

	if pixelWidth("aaaaallH!") != 57 {
		t.Fatalf("fixture is %d pixels, want 57", pixelWidth("aaaaallH!"))
	}

	cols, err := f.GetCols(sheet)
	if err != nil || len(cols) != 6 {
		t.Fatalf("cols = %v, %v", cols, err)
	}

	if w := fitWidth(t, f, sheet, "F"); w != 9.140625 {
		t.Errorf("F = %v, want 9.140625", w)
	}
}

func TestCustomPageNumberMeasuredByStoredText(t *testing.T) {
	cases := map[float64]int{4: 1, 19.5: 4, -250.75: 7, 1234567: 7, 0: 1, -7: 2, 3.14159: 7, 1.0: 1, 0.1 + 0.2: 3, 1e16: 17}
	for v, n := range cases {
		f, sheet := fitSheet(t, func(f *excelize.File, sheet string) error { return f.SetCellFloat(sheet, "A1", v, -1, 64) })
		want, _ := columnWidth(7 * n)

		if got := fitWidth(t, f, sheet, "A"); got != want {
			t.Errorf("%v: width %v, want %v (%d characters)", v, got, want, n)
		}
	}
}
