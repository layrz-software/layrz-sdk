package reports

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// modelGroupedMatrix is the column-major matrix the grouped-header tests share, mirroring GROUPED_MATRIX in the Python tests.
var modelGroupedMatrix = [][]any{{"Asset"}, {"Speed", "Max"}, {"Speed", "Avg"}}

// modelHdr returns a header with the defaults and the given content.
func modelHdr(content any) ReportHeader { return NewReportHeader(content) }

// modelHdrSpan returns a header with the defaults, the given content and spans.
func modelHdrSpan(content any, colspan, rowspan int) ReportHeader {
	h := NewReportHeader(content)
	h.Colspan, h.Rowspan = colspan, rowspan

	return h
}

// modelRows returns one row of three cells, matching the grouped fixtures.
func modelRows() []ReportRow {
	return []ReportRow{{Content: []ReportCol{NewReportCol("a"), NewReportCol("b"), NewReportCol("c")}}}
}

// modelGroupedPage builds the page of the Python _grouped_page helper.
func modelGroupedPage(t testing.TB, freeze bool) *ReportPage {
	t.Helper()

	p, err := NewReportPageFromHeaderMatrix("Trips", modelGroupedMatrix, modelRows(), freeze)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// modelContents lists the content of every header of every row.
func modelContents(rows [][]ReportHeader) [][]any {
	out := make([][]any, len(rows))
	for i, row := range rows {
		out[i] = make([]any, len(row))
		for j, h := range row {
			out[i][j] = h.Content
		}
	}

	return out
}

func TestFlatPageIsUnchanged(t *testing.T) {
	first, second := modelHdr("A"), modelHdr("B")
	p := &ReportPage{Name: "Flat", Headers: []ReportHeader{first, second}}

	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	if len(p.HeaderRows) != 0 {
		t.Errorf("HeaderRows = %v, want none", p.HeaderRows)
	}

	if want := [][]ReportHeader{{first, second}}; !reflect.DeepEqual(p.ResolvedHeaderRows(), want) {
		t.Errorf("ResolvedHeaderRows() = %v, want %v", p.ResolvedHeaderRows(), want)
	}

	if p.HeaderDepth() != 1 || p.ColumnCount() != 2 {
		t.Errorf("depth, columns = %d, %d, want 1, 2", p.HeaderDepth(), p.ColumnCount())
	}

	if !reflect.DeepEqual(p.Headers[0], first) {
		t.Errorf("Headers[0] = %v, want %v", p.Headers[0], first)
	}
}

func TestHeadersDerivedFromHeaderRows(t *testing.T) {
	p := modelGroupedPage(t, false)

	if want := []any{"Asset", "Max", "Avg"}; !reflect.DeepEqual(modelContents([][]ReportHeader{p.Headers})[0], want) {
		t.Errorf("Headers = %v, want %v", p.Headers, want)
	}

	if p.ColumnCount() != 3 || p.HeaderDepth() != 2 {
		t.Errorf("columns, depth = %d, %d, want 3, 2", p.ColumnCount(), p.HeaderDepth())
	}
}

func TestLeafColspanRepeatsPerColumn(t *testing.T) {
	leaf := modelHdrSpan("Shared", 2, 1)
	p := &ReportPage{Name: "Wide", HeaderRows: [][]ReportHeader{{modelHdrSpan("Group", 2, 1)}, {leaf}}}

	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	if p.ColumnCount() != 2 {
		t.Fatalf("ColumnCount() = %d, want 2", p.ColumnCount())
	}

	if !reflect.DeepEqual(p.Headers[0], leaf) || !reflect.DeepEqual(p.Headers[1], leaf) {
		t.Errorf("Headers = %v, want the leaf twice", p.Headers)
	}
}

func TestHoleRaises(t *testing.T) {
	p := &ReportPage{Name: "Holed", HeaderRows: [][]ReportHeader{{modelHdr("A")}, {modelHdr("B"), modelHdr("C")}}}

	err := p.Validate()
	if err == nil || !strings.Contains(err.Error(), "hole") || !errors.Is(err, ErrHeaderLayout) {
		t.Errorf("Validate() = %v, want a hole error wrapping ErrHeaderLayout", err)
	}
}

func TestOverlapRaises(t *testing.T) {
	p := &ReportPage{Name: "Overlapping", HeaderRows: [][]ReportHeader{
		{modelHdr("A"), modelHdrSpan("B", 1, 2)},
		{modelHdrSpan("C", 2, 1)},
	}}

	err := p.Validate()
	if err == nil || !strings.Contains(err.Error(), "overlaps") || !errors.Is(err, ErrHeaderLayout) {
		t.Errorf("Validate() = %v, want an overlap error wrapping ErrHeaderLayout", err)
	}
}

func TestRowspanOverflowRaises(t *testing.T) {
	p := &ReportPage{Name: "Deep", HeaderRows: [][]ReportHeader{{modelHdrSpan("A", 1, 3)}, {modelHdr("B")}}}

	err := p.Validate()
	if err == nil || !strings.Contains(err.Error(), "only has 2 row") || !errors.Is(err, ErrHeaderLayout) {
		t.Errorf("Validate() = %v, want a rowspan overflow error wrapping ErrHeaderLayout", err)
	}
}

func TestHeadersAndHeaderRowsConflictRaises(t *testing.T) {
	rows, err := CollapseHeaderMatrix(modelGroupedMatrix)
	if err != nil {
		t.Fatal(err)
	}

	p := &ReportPage{Name: "Conflict", Headers: []ReportHeader{modelHdr("A"), modelHdr("B")}, HeaderRows: rows}

	err = p.Validate()
	if err == nil || !strings.Contains(err.Error(), "resolves to 3") || !errors.Is(err, ErrHeaderMismatch) {
		t.Errorf("Validate() = %v, want a mismatch error wrapping ErrHeaderMismatch", err)
	}
}

func TestFlatHeaderWithSpanIsValidatedAtConstruction(t *testing.T) {
	// A span on a flat headers list must fail fast, not halfway through an export.
	p := &ReportPage{Name: "Flat", Headers: []ReportHeader{modelHdrSpan("A", 1, 2)}}

	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "only has 1 row") {
		t.Errorf("Validate() = %v, want an error containing %q", err, "only has 1 row")
	}

	var decoded ReportPage
	err := json.Unmarshal([]byte(`{"name":"Flat","headers":[{"content":"A","rowspan":2}]}`), &decoded)
	if err == nil || !strings.Contains(err.Error(), "only has 1 row") {
		t.Errorf("Unmarshal() = %v, want an error containing %q", err, "only has 1 row")
	}
}

func TestValidateIsIdempotent(t *testing.T) {
	p := modelGroupedPage(t, false)
	before := append([]ReportHeader(nil), p.Headers...)

	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(before, p.Headers) {
		t.Errorf("second Validate changed Headers: %v -> %v", before, p.Headers)
	}
}

func TestPageWithoutHeaders(t *testing.T) {
	p := &ReportPage{Name: "Bare"}

	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	if p.HeaderDepth() != 0 || p.ColumnCount() != 0 || len(p.ResolvedHeaderRows()) != 0 {
		t.Errorf("bare page: depth %d, columns %d, rows %v", p.HeaderDepth(), p.ColumnCount(), p.ResolvedHeaderRows())
	}

	if p.PageName() != "Bare" {
		t.Errorf("PageName() = %q, want Bare", p.PageName())
	}

	var _ Page = p
}

func TestNewReportPageFromHeaderMatrix(t *testing.T) {
	rows := modelRows()
	p := modelGroupedPage(t, true)

	if p.Name != "Trips" || !p.FreezeHeader || len(p.Rows) != 1 || len(p.Rows[0].Content) != 3 {
		t.Errorf("unexpected page %+v", p)
	}

	rows[0].Compact = true
	if p.Rows[0].Compact {
		t.Error("the rows slice was not copied")
	}

	if _, err := NewReportPageFromHeaderMatrix("X", [][]any{{"A"}, {}}, nil, false); !errors.Is(err, ErrHeaderMatrix) {
		t.Errorf("empty column error = %v, want ErrHeaderMatrix", err)
	}

	empty, err := NewReportPageFromHeaderMatrix("X", nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}

	if empty.HeaderDepth() != 0 || empty.Rows == nil {
		t.Errorf("empty matrix page = %+v", empty)
	}
}

func TestPageJSONRoundTrip(t *testing.T) {
	p := modelGroupedPage(t, true)

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}

	var got ReportPage
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(*p, got) {
		t.Errorf("round trip =\n%+v\nwant\n%+v", got, *p)
	}

	again, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}

	if string(again) != string(data) {
		t.Errorf("second marshal differs:\n%s\n%s", again, data)
	}
}

func TestPageMarshalEmitsEmptyListsNotNull(t *testing.T) {
	data, err := json.Marshal(ReportPage{Name: "Empty"})
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"name":"Empty","headers":[],"header_rows":[],"rows":[],"freeze_header":false}`
	if string(data) != want {
		t.Errorf("Marshal = %s, want %s", data, want)
	}
}

func TestPageUnmarshalDefaultsAndErrors(t *testing.T) {
	var p ReportPage
	if err := json.Unmarshal([]byte(`{"name":"N"}`), &p); err != nil {
		t.Fatal(err)
	}

	if p.Headers == nil || p.HeaderRows == nil || p.Rows == nil || p.FreezeHeader {
		t.Errorf("defaults not applied: %#v", p)
	}

	tests := map[string]string{
		"missing name":  `{}`,
		"null name":     `{"name":null}`,
		"null headers":  `{"name":"N","headers":null}`,
		"null rows":     `{"name":"N","rows":null}`,
		"bad freeze":    `{"name":"N","freeze_header":"x"}`,
		"hole":          `{"name":"N","header_rows":[[{"content":"A"}],[{"content":"B"},{"content":"C"}]]}`,
		"mismatch":      `{"name":"N","headers":[{"content":"A"}],"header_rows":[[{"content":"A"},{"content":"B"}]]}`,
		"not an object": `"page"`,
	}

	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			var q ReportPage
			if err := json.Unmarshal([]byte(doc), &q); err == nil {
				t.Fatalf("Unmarshal(%s) succeeded, want an error", doc)
			}
		})
	}
}

func TestPageUnmarshalDerivesHeaders(t *testing.T) {
	doc := `{"name":"N","header_rows":[[{"content":"G","colspan":2}],[{"content":"A"},{"content":"B"}]]}`

	var p ReportPage
	if err := json.Unmarshal([]byte(doc), &p); err != nil {
		t.Fatal(err)
	}

	if got := modelContents([][]ReportHeader{p.Headers})[0]; !reflect.DeepEqual(got, []any{"A", "B"}) {
		t.Errorf("Headers = %v, want [A B]", got)
	}
}
