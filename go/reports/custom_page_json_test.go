package reports

import (
	"encoding/json"
	"testing"

	"github.com/xuri/excelize/v2"
)

// customJSONBuilder is a builder for the custom pages of the JSON tests; the JSON export never calls it.
func customJSONBuilder(*excelize.File, string) error { return nil }

// customJSONMixed returns a report that interleaves custom pages with regular ones.
func customJSONMixed() Report {
	return Report{
		Name: "mixed",
		Pages: []Page{
			&CustomReportPage{Name: "Custom first", Builder: customJSONBuilder},
			&ReportPage{Name: "Alpha", Headers: []ReportHeader{modelHdr("A")}},
			&CustomReportPage{Name: "Custom middle", Builder: customJSONBuilder},
			&ReportPage{Name: "Beta", Headers: []ReportHeader{modelHdr("B")}},
			&CustomReportPage{Name: "Custom last"},
		},
	}
}

// TestCustomPagesAreSkippedByExportJSON checks that custom pages vanish from the JSON export while the regular pages
// keep their relative order, even when the custom pages have no builder.
func TestCustomPagesAreSkippedByExportJSON(t *testing.T) {
	out := jsonExport(t, customJSONMixed())

	if out.Name != "mixed" || out.IsProtected != nil {
		t.Errorf("report = %q protected %v, want mixed and not protected", out.Name, out.IsProtected)
	}

	if len(out.Pages) != 2 || out.Pages[0].Name != "Alpha" || out.Pages[1].Name != "Beta" {
		t.Fatalf("pages = %+v, want Alpha then Beta", out.Pages)
	}
}

// TestCustomPagesOnlyExportAnEmptyPageList checks that a report made only of custom pages exports "pages": [].
func TestCustomPagesOnlyExportAnEmptyPageList(t *testing.T) {
	r := Report{Name: "only custom", Pages: []Page{&CustomReportPage{Name: "One", Builder: customJSONBuilder}}}

	data, err := json.Marshal(jsonExport(t, r))
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"name":"only custom","pages":[]}`; string(data) != want {
		t.Errorf("JSON = %s, want %s", data, want)
	}
}

// TestReportWithCustomPagesMarshals checks that a report holding custom pages marshals without error, that a custom
// page appears as {"name": ...} and that the order of the pages is kept.
func TestReportWithCustomPagesMarshals(t *testing.T) {
	data, err := json.Marshal(customJSONMixed())
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got struct {
		Name  string            `json:"name"`
		Pages []json.RawMessage `json:"pages"`
	}

	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	if got.Name != "mixed" || len(got.Pages) != 5 {
		t.Fatalf("report = %q with %d pages, want mixed with 5: %s", got.Name, len(got.Pages), data)
	}

	for i, want := range map[int]string{0: "Custom first", 2: "Custom middle", 4: "Custom last"} {
		if string(got.Pages[i]) != `{"name":"`+want+`"}` {
			t.Errorf("page %d = %s, want only the name %q", i, got.Pages[i], want)
		}
	}

	for i, want := range map[int]string{1: "Alpha", 3: "Beta"} {
		var page struct {
			Name    string          `json:"name"`
			Headers json.RawMessage `json:"headers"`
		}

		if err := json.Unmarshal(got.Pages[i], &page); err != nil || page.Name != want || page.Headers == nil {
			t.Errorf("page %d = %s, want the full regular page %q", i, got.Pages[i], want)
		}
	}
}
