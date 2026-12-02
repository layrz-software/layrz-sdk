package reports

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
)

// xlsxwFill is a builder that writes a few cells, one of them long.
func xlsxwFill(f *excelize.File, sheet string) error {
	for axis, v := range map[string]string{"A1": "short", "B1": "a considerably longer piece of text", "A2": "x"} {
		if err := f.SetCellStr(sheet, axis, v); err != nil {
			return err
		}
	}

	return nil
}

func TestWriteCallsTheCustomBuilder(t *testing.T) {
	var calls []string

	page := &CustomReportPage{Name: "Mine: 1", Builder: func(f *excelize.File, sheet string) error {
		calls = append(calls, sheet)

		return xlsxwFill(f, sheet)
	}}

	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{xlsxwSimple("Data").Pages[0], page}}, ExportOptions{})

	if !reflect.DeepEqual(calls, []string{"Mine 1"}) {
		t.Fatalf("builder calls = %v, want one call with the sanitised sheet name", calls)
	}

	f := xlsxwOpen(t, data)
	if v, _ := f.GetCellValue("Mine 1", "B1"); v != "a considerably longer piece of text" {
		t.Errorf("B1 = %q", v)
	}

	short, _ := f.GetColWidth("Mine 1", "A")
	long, _ := f.GetColWidth("Mine 1", "B")

	if long <= short || long < 20 {
		t.Errorf("widths A=%v B=%v, want the long column fitted wider", short, long)
	}

	if dim, _ := f.GetSheetDimension("Mine 1"); dim != "A1:B2" {
		t.Errorf("dimension = %q, want A1:B2", dim)
	}
}

func TestWriteCustomPageWithoutBuilder(t *testing.T) {
	var buf bytes.Buffer

	r := Report{Name: "r", Pages: []Page{xlsxwSimple("Data").Pages[0], &CustomReportPage{Name: "NoBuilder"}}}

	_, err := r.Write(&buf, ExportOptions{})
	if !errors.Is(err, ErrMissingBuilder) {
		t.Errorf("error = %v, want ErrMissingBuilder", err)
	}

	if buf.Len() != 0 {
		t.Errorf("wrote %d bytes on error", buf.Len())
	}
}

func TestWritePropagatesBuilderErrors(t *testing.T) {
	errBuilder := errors.New("builder failed")
	page := &CustomReportPage{Name: "Boom", Builder: func(*excelize.File, string) error { return errBuilder }}

	var buf bytes.Buffer

	_, err := Report{Name: "r", Pages: []Page{page}}.Write(&buf, ExportOptions{})
	if !errors.Is(err, errBuilder) {
		t.Errorf("error = %v, want the builder error", err)
	}

	if buf.Len() != 0 {
		t.Errorf("wrote %d bytes on error", buf.Len())
	}
}

func TestWriteCustomPageThatWritesNothing(t *testing.T) {
	page := &CustomReportPage{Name: "Blank", Builder: func(*excelize.File, string) error { return nil }}
	data, _ := xlsxwWrite(t, Report{Name: "r", Pages: []Page{page}}, ExportOptions{})

	if got := xlsxwOpen(t, data).GetSheetList(); !reflect.DeepEqual(got, []string{"Blank"}) {
		t.Errorf("sheets = %v, want [Blank]", got)
	}
}

func TestCustomReportPageMarshalsItsName(t *testing.T) {
	page := &CustomReportPage{Name: "Mine", Builder: xlsxwFill}

	got, err := json.Marshal(page)
	if err != nil || string(got) != `{"name":"Mine"}` {
		t.Errorf("Marshal = %s, %v, want {\"name\":\"Mine\"}", got, err)
	}

	if page.PageName() != "Mine" {
		t.Errorf("PageName = %q", page.PageName())
	}
}

func TestJSONExportSkipsCustomPages(t *testing.T) {
	r := Report{Name: "r", Pages: []Page{&CustomReportPage{Name: "Mine", Builder: xlsxwFill}, xlsxwSimple("Data").Pages[0]}}

	out, err := r.ExportJSON("")
	if err != nil {
		t.Fatal(err)
	}

	if len(out.Pages) != 1 || out.Pages[0].Name != "Data" {
		t.Errorf("pages = %+v, want only Data", out.Pages)
	}
}
