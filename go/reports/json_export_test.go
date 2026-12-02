package reports

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// jsonParityDir is the directory with the Python-generated fixtures.
const jsonParityDir = "testdata/parity"

// jsonExport exports r without a password, failing the test on error.
func jsonExport(t testing.TB, r Report) JSONReport {
	t.Helper()

	out, err := r.ExportJSON("")
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	return out
}

// jsonDecoded marshals v and decodes it into generic JSON, which is what the semantic comparisons work on.
func jsonDecoded(t testing.TB, v any) any {
	t.Helper()

	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	return out
}

// jsonPageMap returns the first exported page as generic JSON.
func jsonPageMap(t testing.TB, r Report) map[string]any {
	t.Helper()

	pages := jsonDecoded(t, jsonExport(t, r)).(map[string]any)["pages"].([]any)
	if len(pages) == 0 {
		t.Fatal("no exported pages")
	}

	return pages[0].(map[string]any)
}

func TestExportJSONFlatIsUnchanged(t *testing.T) {
	page := &ReportPage{
		Name:    "Flat",
		Headers: []ReportHeader{modelHdr("A")},
		Rows:    []ReportRow{{Content: []ReportCol{NewReportCol("a")}}},
	}
	pj := jsonPageMap(t, Report{Name: "r", Pages: []Page{page}})

	if _, ok := pj["header_rows"]; ok {
		t.Error("flat page must not export header_rows")
	}

	wantHeaders := []any{map[string]any{"content": "A", "text_color": "#000000", "color": "#ffffff"}}
	if !reflect.DeepEqual(pj["headers"], wantHeaders) {
		t.Errorf("headers = %v, want %v", pj["headers"], wantHeaders)
	}

	wantCells := []any{map[string]any{"content": "a", "text_color": "#000000", "color": "#ffffff", "data_type": "STR"}}
	got := pj["rows"].([]any)[0].(map[string]any)["content"]
	if !reflect.DeepEqual(got, wantCells) {
		t.Errorf("cells = %v, want %v", got, wantCells)
	}
}

func TestExportJSONGroupedShape(t *testing.T) {
	pj := jsonPageMap(t, Report{Name: "r", Pages: []Page{modelGroupedPage(t, false)}})

	headers := pj["headers"].([]any)
	contents := make([]any, 0, len(headers))
	for _, h := range headers {
		contents = append(contents, h.(map[string]any)["content"])
	}

	if want := []any{"Asset", "Max", "Avg"}; !reflect.DeepEqual(contents, want) {
		t.Errorf("leaf headers = %v, want %v", contents, want)
	}

	headerRows := pj["header_rows"].([]any)
	if len(headerRows) != 2 {
		t.Fatalf("header_rows has %d rows, want 2", len(headerRows))
	}

	type spanned struct {
		content          any
		colspan, rowspan float64
	}

	first := headerRows[0].([]any)
	got := make([]spanned, 0, len(first))
	for _, c := range first {
		m := c.(map[string]any)
		got = append(got, spanned{m["content"], m["colspan"].(float64), m["rowspan"].(float64)})
	}

	want := []spanned{{"Asset", 1, 2}, {"Speed", 2, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("first header row = %v, want %v", got, want)
	}
}

func TestExportJSONPasswordReturnsStub(t *testing.T) {
	r := Report{Name: "secret", Pages: []Page{modelGroupedPage(t, false)}}

	out, err := r.ExportJSON("hunter2")
	if err != nil {
		t.Fatal(err)
	}

	if out.IsProtected == nil || !*out.IsProtected {
		t.Fatalf("IsProtected = %v, want true", out.IsProtected)
	}

	if out.Name != "secret" || out.Pages == nil || len(out.Pages) != 0 {
		t.Errorf("stub = %+v", out)
	}

	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"name":"secret","is_protected":true,"pages":[]}`; string(data) != want {
		t.Errorf("stub JSON = %s, want %s", data, want)
	}
}

func TestExportJSONUnprotectedOmitsIsProtected(t *testing.T) {
	data, err := json.Marshal(jsonExport(t, Report{Name: "r"}))
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"name":"r","pages":[]}`; string(data) != want {
		t.Errorf("JSON = %s, want %s", data, want)
	}
}

func TestExportJSONDatetimeBecomesEpochSeconds(t *testing.T) {
	tests := []struct {
		name string
		in   time.Time
		want float64
	}{
		{"utc", time.Date(2024, 3, 9, 5, 5, 4, 0, time.UTC), 1709960704},
		{"offset keeps the instant", time.Date(2024, 3, 9, 7, 5, 4, 0, time.FixedZone("", 2*3600)), 1709960704},
		{"microseconds", time.Date(2024, 3, 9, 5, 5, 4, 123456000, time.UTC), 1709960704.123456},
		{"sub-microsecond truncated", time.Date(2024, 3, 9, 5, 5, 4, 123456999, time.UTC), 1709960704.123456},
		{"before epoch", time.Date(1969, 12, 31, 23, 59, 59, 500000000, time.UTC), -0.5},
		{"epoch", time.Unix(0, 0), 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			col := NewReportCol(tc.in)
			col.DataType = DataTypeDatetime
			page := &ReportPage{Name: "p", Headers: []ReportHeader{modelHdr("T")}, Rows: []ReportRow{{Content: []ReportCol{col}}}}

			cell := jsonExport(t, Report{Pages: []Page{page}}).Pages[0].Rows[0].Content[0]
			if got, ok := cell.Content.(float64); !ok || got != tc.want {
				t.Errorf("content = %#v, want %v", cell.Content, tc.want)
			}

			if cell.DataType != "DATETIME" {
				t.Errorf("data_type = %q, want DATETIME", cell.DataType)
			}
		})
	}
}

func TestExportJSONDatetimePointer(t *testing.T) {
	ts := time.Date(2024, 3, 9, 5, 5, 4, 0, time.UTC)
	col := NewReportCol(&ts)
	col.DataType = DataTypeDatetime
	page := &ReportPage{Name: "p", Rows: []ReportRow{{Content: []ReportCol{col}}}}

	got := jsonExport(t, Report{Pages: []Page{page}}).Pages[0].Rows[0].Content[0].Content
	if got != float64(1709960704) {
		t.Errorf("content = %#v", got)
	}
}

func TestExportJSONDatetimeRejectsOtherContent(t *testing.T) {
	var nilTime *time.Time

	for name, content := range map[string]any{"string": "2024-03-09", "number": 12, "nil": nil, "nil pointer": nilTime} {
		t.Run(name, func(t *testing.T) {
			col := NewReportCol(content)
			col.DataType = DataTypeDatetime
			page := &ReportPage{Name: "Dates", Rows: []ReportRow{{Content: []ReportCol{col}}}}

			_, err := Report{Name: "r", Pages: []Page{page}}.ExportJSON("")
			if !errors.Is(err, errJSONDatetimeContent) {
				t.Fatalf("err = %v, want errJSONDatetimeContent", err)
			}

			if !strings.Contains(err.Error(), `"Dates"`) {
				t.Errorf("error %q does not name the page", err)
			}
		})
	}
}

func TestExportJSONInvalidColor(t *testing.T) {
	badHeader := modelHdr("H")
	badHeader.Color = "red"

	badCell := NewReportCol("x")
	badCell.Color = "#12"

	badGroup := modelHdr("G")
	badGroup.Color = "nope"

	tests := map[string]*ReportPage{
		"header":     {Name: "p", Headers: []ReportHeader{badHeader}},
		"cell":       {Name: "p", Rows: []ReportRow{{Content: []ReportCol{badCell}}}},
		"header row": {Name: "p", HeaderRows: [][]ReportHeader{{badGroup}}},
	}

	for name, page := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Report{Name: "r", Pages: []Page{page}}.ExportJSON("")
			if !errors.Is(err, xlsxcompat.ErrInvalidColor) {
				t.Fatalf("err = %v, want ErrInvalidColor", err)
			}
		})
	}
}

func TestExportJSONInvalidPage(t *testing.T) {
	page := &ReportPage{Name: "p", Headers: []ReportHeader{modelHdr("A"), modelHdr("B")}, HeaderRows: [][]ReportHeader{{modelHdr("A")}}}

	if _, err := (Report{Pages: []Page{page}}).ExportJSON(""); !errors.Is(err, ErrHeaderMismatch) {
		t.Errorf("err = %v, want ErrHeaderMismatch", err)
	}

	if _, err := (Report{Pages: []Page{(*ReportPage)(nil)}}).ExportJSON(""); !errors.Is(err, errJSONNilPage) {
		t.Errorf("nil page: err = %v, want errJSONNilPage", err)
	}
}

func TestExportJSONDoesNotMutateReport(t *testing.T) {
	page := modelGroupedPage(t, false)
	page.Headers = nil // as if only header_rows had been declared

	r := Report{Name: "r", Pages: []Page{page}}
	before := jsonDecoded(t, r)

	pj := jsonPageMap(t, r)
	if len(pj["headers"].([]any)) != 3 {
		t.Fatalf("exported headers = %v, want 3 derived leaves", pj["headers"])
	}

	if page.Headers != nil {
		t.Errorf("ExportJSON filled the caller's page.Headers: %v", page.Headers)
	}

	if after := jsonDecoded(t, r); !reflect.DeepEqual(before, after) {
		t.Errorf("report changed:\nbefore %v\nafter  %v", before, after)
	}
}

func TestExportJSONSkipsNonReportPages(t *testing.T) {
	r := Report{Name: "r", Pages: []Page{&ReportPage{Name: "one"}, jsonOtherPage{}, &ReportPage{Name: "two"}}}

	out := jsonExport(t, r)
	if len(out.Pages) != 2 || out.Pages[0].Name != "one" || out.Pages[1].Name != "two" {
		t.Errorf("pages = %+v, want one and two", out.Pages)
	}
}

// jsonOtherPage is a Page that is not a *ReportPage.
type jsonOtherPage struct{}

func (jsonOtherPage) PageName() string { return "other" }
func (jsonOtherPage) reportPage()      {}

func TestExportJSONEmptyListsAreNotNull(t *testing.T) {
	r := Report{Name: "r", Pages: []Page{&ReportPage{Name: "p", Rows: []ReportRow{{}}}}}

	data, err := json.Marshal(jsonExport(t, r))
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"name":"r","pages":[{"name":"p","headers":[],"rows":[{"content":[],"compact":false}]}]}`; string(data) != want {
		t.Errorf("JSON = %s\nwant   %s", data, want)
	}
}

func TestExportJSONEffectiveDefaults(t *testing.T) {
	page := &ReportPage{
		Name:    "p",
		Headers: []ReportHeader{{Content: "H"}},
		Rows:    []ReportRow{{Content: []ReportCol{{Content: "x"}}, Compact: true}},
	}

	out := jsonExport(t, Report{Pages: []Page{page}}).Pages[0]
	if h := out.Headers[0]; h.Color != "#ffffff" || h.TextColor != "#000000" {
		t.Errorf("header = %+v", h)
	}

	row := out.Rows[0]
	if c := row.Content[0]; c.Color != "#ffffff" || c.DataType != "STR" || !row.Compact {
		t.Errorf("row = %+v", row)
	}
}

func TestExportJSONDarkColorUsesWhiteText(t *testing.T) {
	h := modelHdr("H")
	h.Color = "#000000"

	out := jsonExport(t, Report{Pages: []Page{&ReportPage{Name: "p", Headers: []ReportHeader{h}}}}).Pages[0]
	if got := out.Headers[0]; got.TextColor != "#ffffff" || got.Color != "#000000" {
		t.Errorf("header = %+v", got)
	}
}

func TestJSONEpochSecondsIsCorrectlyRounded(t *testing.T) {
	// 1709960704.123457 is not representable; the nearest double must win, as in Python's int/int true division.
	got, err := jsonEpochSeconds(time.Date(2024, 3, 9, 5, 5, 4, 123457000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	want, err := strconv.ParseFloat("1709960704.123457", 64)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestExportJSONParityFixtures compares the export of every fixture with the output of the Python exporter.
func TestExportJSONParityFixtures(t *testing.T) {
	definitions, err := filepath.Glob(filepath.Join(jsonParityDir, "*.definition.json"))
	if err != nil || len(definitions) == 0 {
		t.Fatalf("no fixtures found: %v", err)
	}

	for _, def := range definitions {
		name := strings.TrimSuffix(filepath.Base(def), ".definition.json")

		t.Run(name, func(t *testing.T) {
			report := jsonLoadDefinition(t, def)

			expected, err := os.ReadFile(filepath.Join(jsonParityDir, name+".expected.json"))
			if err != nil {
				t.Fatal(err)
			}

			var want any
			if err := json.Unmarshal(expected, &want); err != nil {
				t.Fatal(err)
			}

			if got := jsonDecoded(t, jsonExport(t, report)); !reflect.DeepEqual(got, want) {
				gotJSON, _ := json.MarshalIndent(got, "", "  ")
				t.Errorf("export differs from the Python output\ngot:\n%s\nwant:\n%s", gotJSON, expected)
			}
		})
	}
}

// jsonLoadDefinition reads a fixture definition and turns the RFC 3339 content of its DATETIME cells into time.Time,
// the convention documented in testdata/parity/README.md.
func jsonLoadDefinition(t testing.TB, path string) Report {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	for _, p := range report.Pages {
		page := p.(*ReportPage)

		for r := range page.Rows {
			for c := range page.Rows[r].Content {
				col := &page.Rows[r].Content[c]
				if col.EffectiveDataType() != DataTypeDatetime {
					continue
				}

				s, ok := col.Content.(string)
				if !ok {
					t.Fatalf("%s: datetime content %#v is not a string", path, col.Content)
				}

				ts, err := time.Parse(time.RFC3339Nano, s)
				if err != nil {
					t.Fatalf("%s: %v", path, err)
				}

				col.Content = ts
			}
		}
	}

	return report
}
