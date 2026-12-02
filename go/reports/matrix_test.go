package reports

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

type modelLabelShape struct {
	content          any
	colspan, rowspan int
}

func modelShapes(rows [][]ReportHeader) [][]modelLabelShape {
	out := make([][]modelLabelShape, len(rows))
	for i, row := range rows {
		out[i] = make([]modelLabelShape, len(row))
		for j, h := range row {
			out[i][j] = modelLabelShape{h.Content, h.Colspan, h.Rowspan}
		}
	}

	return out
}

func TestMatrixMergesSharedGroup(t *testing.T) {
	rows, err := CollapseHeaderMatrix(modelGroupedMatrix)
	if err != nil {
		t.Fatal(err)
	}

	want := [][]modelLabelShape{
		{{"Asset", 1, 2}, {"Speed", 2, 1}},
		{{"Max", 1, 1}, {"Avg", 1, 1}},
	}
	if got := modelShapes(rows); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatrixKeepsDistinctGroupsApart(t *testing.T) {
	// Two unrelated groups sharing a leaf label must not merge.
	rows, err := CollapseHeaderMatrix([][]any{{"In", "Total"}, {"Out", "Total"}})
	if err != nil {
		t.Fatal(err)
	}

	want := [][]modelLabelShape{
		{{"In", 1, 1}, {"Out", 1, 1}},
		{{"Total", 1, 1}, {"Total", 1, 1}},
	}
	if got := modelShapes(rows); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatrixDoesNotMergeDifferentlyStyledLabels(t *testing.T) {
	red := modelHdr("Speed")
	red.Color = "#ff0000"

	rows, err := CollapseHeaderMatrix([][]any{{red, "Max"}, {modelHdr("Speed"), "Avg"}})
	if err != nil {
		t.Fatal(err)
	}

	if len(rows[0]) != 2 || rows[0][0].Colspan != 1 || rows[0][1].Colspan != 1 {
		t.Errorf("first row = %v, want two unmerged cells", modelShapes(rows)[0])
	}
}

func TestMatrixPadsShortStackDownward(t *testing.T) {
	rows, err := CollapseHeaderMatrix([][]any{{"Asset"}, {"Speed", "Max"}})
	if err != nil {
		t.Fatal(err)
	}

	if rows[0][0].Content != "Asset" || rows[0][0].Rowspan != 2 {
		t.Errorf("first cell = %+v, want Asset with rowspan 2", rows[0][0])
	}
}

func TestMatrixRejectsEmptyColumn(t *testing.T) {
	_, err := CollapseHeaderMatrix([][]any{{"Asset"}, {}})
	if err == nil || err.Error() != "Column 1 of the header matrix declares no headers" || !errors.Is(err, ErrHeaderMatrix) {
		t.Errorf("error = %v, want the empty column error wrapping ErrHeaderMatrix", err)
	}
}

func TestMatrixAcceptsReportHeaderInstances(t *testing.T) {
	bold := modelHdr("Asset")
	bold.Bold = true

	for name, item := range map[string]any{"value": bold, "pointer": &bold} {
		rows, err := CollapseHeaderMatrix([][]any{{item}})
		if err != nil {
			t.Fatal(name, err)
		}

		if !rows[0][0].Bold {
			t.Errorf("%s: Bold was lost: %+v", name, rows[0][0])
		}
	}
}

func TestMatrixEmptyAndRawValues(t *testing.T) {
	rows, err := CollapseHeaderMatrix(nil)
	if err != nil || rows == nil || len(rows) != 0 {
		t.Errorf("empty matrix = (%v, %v), want ([], nil)", rows, err)
	}

	rows, err = CollapseHeaderMatrix([][]any{{"x"}, {(*ReportHeader)(nil)}})
	if err != nil {
		t.Fatal(err)
	}

	if got := rows[0][1]; got.Content != (*ReportHeader)(nil) || got.Color != DefaultColor || got.Align != enums.TextAlignmentCenter {
		t.Errorf("nil pointer entry = %+v, want a default header wrapping the raw value", got)
	}
}

func TestMatrixMergeIdentityUsesEffectiveValues(t *testing.T) {
	// An unset colour and an explicit default colour are the same label.
	explicit := modelHdr("G")
	unset := ReportHeader{Content: "G"}

	rows, err := CollapseHeaderMatrix([][]any{{explicit}, {unset}})
	if err != nil {
		t.Fatal(err)
	}

	if len(rows[0]) != 1 || rows[0][0].Colspan != 2 {
		t.Errorf("rows = %v, want one merged cell", modelShapes(rows))
	}
}

func TestMatrixMergeIdentityNormalizesNumbers(t *testing.T) {
	instant := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := map[string]struct {
		a, b  any
		merge bool
	}{
		"int and float":         {1, 1.0, true},
		"int and json number":   {2, json.Number("2.0"), true},
		"bool is an int":        {true, 1, true},
		"different numbers":     {1, 2, false},
		"string and number":     {"1", 1, false},
		"equal slices":          {[]any{1, "a"}, []any{1.0, "a"}, true},
		"different slices":      {[]any{1}, []any{2}, false},
		"equal maps":            {map[string]any{"k": 1}, map[string]any{"k": 1.0}, true},
		"same instant":          {instant, instant.In(time.FixedZone("x", 3600)), true},
		"uncomparable no panic": {[]any{[]any{1}}, map[string]any{}, false},
		"nil and nil":           {nil, nil, true},
		"nil and zero":          {nil, 0, false},
		"uint8 and float32":     {uint8(3), float32(3), true},
		"int64 and uint64":      {int64(7), uint64(7), true},
		"unparsable number":     {json.Number("x"), json.Number("x"), true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rows, err := CollapseHeaderMatrix([][]any{{tc.a}, {tc.b}})
			if err != nil {
				t.Fatal(err)
			}

			merged := len(rows[0]) == 1
			if merged != tc.merge {
				t.Errorf("merged = %v, want %v", merged, tc.merge)
			}
		})
	}
}
