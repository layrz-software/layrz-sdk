package reports

import (
	"errors"
	"reflect"
	"testing"
)

type modelCoords struct{ firstRow, firstCol, lastRow, lastCol int }

func TestGridCoordinates(t *testing.T) {
	p := modelGroupedPage(t, false)

	cells, depth, width, err := LayoutHeaderGrid(p.ResolvedHeaderRows())
	if err != nil {
		t.Fatal(err)
	}

	if depth != 2 || width != 3 {
		t.Errorf("depth, width = %d, %d, want 2, 3", depth, width)
	}

	placed := make(map[any]modelCoords)
	for _, c := range cells {
		placed[c.Header.Content] = modelCoords{c.FirstRow, c.FirstCol, c.LastRow, c.LastCol}
	}

	want := map[any]modelCoords{
		"Asset": {0, 0, 1, 0},
		"Speed": {0, 1, 0, 2},
		"Max":   {1, 1, 1, 1},
		"Avg":   {1, 2, 1, 2},
	}
	if !reflect.DeepEqual(placed, want) {
		t.Errorf("placed = %v, want %v", placed, want)
	}
}

func TestIsSingleGuardsMergePrecondition(t *testing.T) {
	p := modelGroupedPage(t, false)

	cells, _, _, err := LayoutHeaderGrid(p.ResolvedHeaderRows())
	if err != nil {
		t.Fatal(err)
	}

	singles := make(map[any]bool)
	for _, c := range cells {
		singles[c.Header.Content] = c.IsSingle()
	}

	want := map[any]bool{"Asset": false, "Speed": false, "Max": true, "Avg": true}
	if !reflect.DeepEqual(singles, want) {
		t.Errorf("IsSingle = %v, want %v", singles, want)
	}
}

func TestLayoutEmptyInputs(t *testing.T) {
	cells, depth, width, err := LayoutHeaderGrid(nil)
	if err != nil || len(cells) != 0 || depth != 0 || width != 0 {
		t.Errorf("nil rows = (%v, %d, %d, %v), want empty", cells, depth, width, err)
	}

	cells, depth, width, err = LayoutHeaderGrid([][]ReportHeader{{}, {}})
	if err != nil || len(cells) != 0 || depth != 2 || width != 0 {
		t.Errorf("empty rows = (%v, %d, %d, %v), want (none, 2, 0, nil)", cells, depth, width, err)
	}
}

func TestLayoutSkipsRowspanCells(t *testing.T) {
	// Row 1 only lists "C": the cursor skips column 0, claimed by A's rowspan.
	cells, _, _, err := LayoutHeaderGrid([][]ReportHeader{{modelHdrSpan("A", 1, 2), modelHdr("B")}, {modelHdr("C")}})
	if err != nil {
		t.Fatal(err)
	}

	if len(cells) != 3 || cells[2].FirstRow != 1 || cells[2].FirstCol != 1 {
		t.Errorf("cells = %+v, want C at (1, 1)", cells)
	}
}

func TestLayoutErrorsWrapSentinel(t *testing.T) {
	_, _, _, err := LayoutHeaderGrid([][]ReportHeader{{modelHdrSpan(7, 1, 2)}})
	if !errors.Is(err, ErrHeaderLayout) {
		t.Fatalf("error = %v, want ErrHeaderLayout", err)
	}

	// A non-string content is rendered like Python's str(), without quotes.
	const want = "Header 7 on header row 0 declares rowspan=2, but the header block only has 1 row(s)"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}

	_, _, _, err = LayoutHeaderGrid([][]ReportHeader{{modelHdr("A"), modelHdrSpan("B", 1, 2)}, {modelHdrSpan("C", 2, 1)}})
	if want := `Header 'C' on header row 1 overlaps 'B' at cell (1, 1)`; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestLeafHeadersDropsUncoveredColumns(t *testing.T) {
	cells := []HeaderCell{{Header: modelHdr("only"), FirstRow: 0, FirstCol: 1, LastRow: 0, LastCol: 1}}

	got := LeafHeaders(cells, 1, 3)
	if len(got) != 1 || got[0].Content != "only" {
		t.Errorf("LeafHeaders = %v, want just [only]", got)
	}
}
