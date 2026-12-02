package reports

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestReportFilename(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123)

	tests := map[string]struct {
		name, want string
	}{
		"plain":       {"Daily report", "Daily report_1700000000123.xlsx"},
		"empty":       {"", "_1700000000123.xlsx"},
		"slash":       {"a/b", "ab_1700000000123.xlsx"},
		"unicode":     {"Informe diario ñ", "Informe diario ñ_1700000000123.xlsx"},
		"zero millis": {"x", "x_1700000000123.xlsx"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := (Report{Name: tc.name}).Filename(now); got != tc.want {
				t.Errorf("Filename() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReportFilenameTruncatesMilliseconds(t *testing.T) {
	now := time.Unix(10, 999_999_999)

	if got := (Report{Name: "r"}).Filename(now); got != "r_10999.xlsx" {
		t.Errorf("Filename() = %q, want r_10999.xlsx", got)
	}
}

func TestReportMarshalEmitsEmptyPages(t *testing.T) {
	data, err := json.Marshal(Report{Name: "R"})
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != `{"name":"R","pages":[]}` {
		t.Errorf("Marshal = %s", data)
	}
}

func TestReportJSONRoundTrip(t *testing.T) {
	in := Report{Name: "Fleet", Pages: []Page{modelGroupedPage(t, true), &ReportPage{
		Name: "Flat", Headers: []ReportHeader{modelHdr("A")}, HeaderRows: [][]ReportHeader{}, Rows: []ReportRow{},
	}}}

	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}

	var out Report
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	if out.Name != "Fleet" || len(out.Pages) != 2 {
		t.Fatalf("decoded %+v", out)
	}

	for i, p := range out.Pages {
		if !reflect.DeepEqual(p, in.Pages[i]) {
			t.Errorf("page %d = %+v, want %+v", i, p, in.Pages[i])
		}
	}

	again, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}

	if string(again) != string(data) {
		t.Errorf("second marshal differs:\n%s\n%s", again, data)
	}
}

func TestReportUnmarshalDefaultsAndErrors(t *testing.T) {
	var r Report
	if err := json.Unmarshal([]byte(`{"name":"R","export_format":"JSON"}`), &r); err != nil || r.Pages == nil || len(r.Pages) != 0 {
		t.Errorf("defaults = (%+v, %v), want empty pages and no error", r, err)
	}

	tests := map[string]string{
		"missing name": `{"pages":[]}`,
		"null pages":   `{"name":"R","pages":null}`,
		"null page":    `{"name":"R","pages":[null]}`,
		"invalid page": `{"name":"R","pages":[{"name":"P","header_rows":[[{"content":"A"}],[{"content":"B"},{"content":"C"}]]}]}`,
		"not object":   `1`,
	}

	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			var q Report
			if err := json.Unmarshal([]byte(doc), &q); err == nil {
				t.Fatalf("Unmarshal(%s) succeeded, want an error", doc)
			}
		})
	}

	err := json.Unmarshal([]byte(tests["invalid page"]), &r)
	if !errors.Is(err, ErrHeaderLayout) {
		t.Errorf("invalid page error = %v, want ErrHeaderLayout", err)
	}
}

func TestReportConfigurationJSON(t *testing.T) {
	data, err := json.Marshal(ReportConfiguration{Title: "T", PagesCount: 3})
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != `{"title":"T","pages_count":3}` {
		t.Errorf("Marshal = %s", data)
	}
}
