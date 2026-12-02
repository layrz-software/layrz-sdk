package reports

import (
	"encoding/xml"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// xlsxwAstral is a code point outside the BMP: two UTF-16 units.
const xlsxwAstral = "\U00020000"

// xlsxwSheetExamples are the worked examples E1 to E10 of the shared sheet-naming rule.
var xlsxwSheetExamples = []struct {
	label string
	pages []string
	want  []string
}{
	{"E1", []string{"Trips", "Trips"}, []string{"Trips", "Trips_2"}},
	{"E2", []string{"Trips", "trips", "TRIPS"}, []string{"Trips", "trips_2", "TRIPS_3"}},
	{"E3", []string{"A", "A", "A_2"}, []string{"A", "A_2", "A_2_2"}},
	{"E4", []string{"***", "Sheet1"}, []string{"Sheet1", "Sheet1_2"}},
	{"E5", []string{"Ventas: Q1", "Ventas Q1"}, []string{"Ventas Q1", "Ventas Q1_2"}},
	{
		"E6", []string{"Resumen mensual 2024 enero", "Resumen mensual 2024 febrero"},
		[]string{"Resumen mensual 2024", "Resumen mensual 2024_2"},
	},
	{
		"E7", []string{strings.Repeat(xlsxwAstral, 20), strings.Repeat(xlsxwAstral, 20)},
		[]string{strings.Repeat(xlsxwAstral, 15), strings.Repeat(xlsxwAstral, 14) + "_2"},
	},
	{"E8", []string{"İ", "i"}, []string{"İ", "i"}},
	{"E9", []string{"Straße", "STRASSE"}, []string{"Straße", "STRASSE"}},
	{"E10", []string{"Página ñ #1: abcdefghijklmnopqrstuv"}, []string{"Página ñ 1 abcdefg"}},
}

// xlsxwWorkbookSheetNames reads the sheet names from xl/workbook.xml, bypassing the spreadsheet library.
func xlsxwWorkbookSheetNames(t testing.TB, data []byte) []string {
	t.Helper()

	var wb struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
		} `xml:"sheets>sheet"`
	}

	if err := xml.Unmarshal(xlsxwPart(t, data, "xl/workbook.xml"), &wb); err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(wb.Sheets))
	for _, s := range wb.Sheets {
		names = append(names, s.Name)
	}

	return names
}

func TestWriteSheetNameExamples(t *testing.T) {
	for _, tc := range xlsxwSheetExamples {
		t.Run(tc.label, func(t *testing.T) {
			data, _ := xlsxwWrite(t, xlsxwSimple(tc.pages...), ExportOptions{})

			if got := xlsxwOpen(t, data).GetSheetList(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("sheets = %q, want %q", got, tc.want)
			}

			if got := xlsxwWorkbookSheetNames(t, data); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("workbook.xml sheets = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteSheetContentFollowsThePage(t *testing.T) {
	r := Report{Name: "r", Pages: []Page{
		xlsxwFlat("Same", false, []string{"first"}),
		xlsxwFlat("same", false, []string{"second"}),
	}}

	data, _ := xlsxwWrite(t, r, ExportOptions{})
	f := xlsxwOpen(t, data)

	for sheet, want := range map[string]string{"Same": "first", "same_2": "second"} {
		if got, _ := f.GetCellValue(sheet, "A1"); got != want {
			t.Errorf("%s!A1 = %q, want %q", sheet, got, want)
		}
	}
}

func TestWriteRejectsNamesTheLibraryWouldMerge(t *testing.T) {
	// The shared rule lowercases like Python, which keeps the final sigma apart from the plain one; the spreadsheet
	// library folds them together and would silently write both pages to one sheet.
	r := xlsxwSimple("ς", "σ")

	var buf strings.Builder

	_, err := r.Write(&buf, ExportOptions{})
	if !errors.Is(err, ErrSheetNameCollision) {
		t.Errorf("error = %v, want ErrSheetNameCollision", err)
	}

	if buf.Len() != 0 {
		t.Errorf("wrote %d bytes on error", buf.Len())
	}
}
