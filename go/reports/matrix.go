package reports

import (
	"encoding/json"
	"reflect"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// mergeKey is the identity of a header label: two neighbouring labels merge only when their keys are equal.
type mergeKey struct {
	content any
	color   string
	align   enums.TextAlignment
	bold    bool
}

// newMergeKey builds the merge identity of h: its content normalised for comparison, effective colour, effective
// alignment and bold.
func newMergeKey(h ReportHeader) mergeKey {
	return mergeKey{
		content: normalizeContent(h.Content),
		color:   h.EffectiveColor(),
		align:   h.EffectiveAlign(),
		bold:    h.Bold,
	}
}

// equal reports whether two keys identify the same label.
func (k mergeKey) equal(o mergeKey) bool {
	return k.color == o.color && k.align == o.align && k.bold == o.bold && reflect.DeepEqual(k.content, o.content)
}

// normalizeContent maps a header content to a form where reflect.DeepEqual follows Python equality: every number
// (including json.Number and bool, which is an int in Python) becomes a float64, instants are compared as UTC
// without monotonic reading, and lists and objects are normalised recursively. Other values are returned unchanged,
// and reflect.DeepEqual never panics on uncomparable types.
func normalizeContent(v any) any {
	switch x := v.(type) {
	case bool:
		if x {
			return float64(1)
		}

		return float64(0)
	case int:
		return float64(x)
	case int8:
		return float64(x)
	case int16:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case uint:
		return float64(x)
	case uint8:
		return float64(x)
	case uint16:
		return float64(x)
	case uint32:
		return float64(x)
	case uint64:
		return float64(x)
	case float32:
		return float64(x)
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return f
		}

		return x
	case time.Time:
		return x.Round(0).UTC()
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = normalizeContent(item)
		}

		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, item := range x {
			out[k] = normalizeContent(item)
		}

		return out
	default:
		return v
	}
}

// matrixHeader converts one matrix entry into a header: ReportHeader and *ReportHeader values are used as they are,
// anything else becomes the content of a header with every default.
func matrixHeader(item any) ReportHeader {
	switch h := item.(type) {
	case ReportHeader:
		return h
	case *ReportHeader:
		if h != nil {
			return *h
		}
	}

	return NewReportHeader(item)
}

// matrixGrid holds the label stacks of a header matrix and answers merge questions about grid positions.
type matrixGrid struct {
	stacks [][]ReportHeader
	keys   [][]mergeKey
	depth  int
}

// samePath reports whether the grid positions (r1, c1) and (r2, c2) have the same merge path: the labels from the top
// row down to the position, each clamped to the last label of its column stack, must be equal one by one.
func (g *matrixGrid) samePath(r1, c1, r2, c2 int) bool {
	n1 := min(r1, len(g.keys[c1])-1) + 1
	n2 := min(r2, len(g.keys[c2])-1) + 1

	if n1 != n2 {
		return false
	}

	for level := range n1 {
		if !g.keys[c1][level].equal(g.keys[c2][level]) {
			return false
		}
	}

	return true
}

// CollapseHeaderMatrix converts a column-major header matrix into row-major header rows carrying explicit spans.
//
// Each entry of columns is one column's label stack, top to bottom, of shape (columns, levels). Entries may be
// ReportHeader or *ReportHeader values, or raw content, which is wrapped with the ReportHeader defaults.
//
// Columns shorter than the deepest one extend their last label downward to the bottom row, so ["Asset"] beside
// ["Speed", "Max"] gives "Asset" a rowspan of 2.
//
// Two neighbouring labels merge only when every label above them merges too, so two unrelated groups that share a
// leaf label stay apart:
//
//	[["In", "Total"], ["Out", "Total"]]  ->  "In" | "Out"  over  "Total" | "Total"  (two separate cells)
//
// Label identity is the content (numbers compare by value, so 1 and 1.0 are the same label), the effective colour,
// the effective alignment and bold, so labels that render differently never merge. Two columns whose stacks are
// identical all the way down do merge, which is indistinguishable from a real group; build HeaderRows by hand if you
// need them kept apart.
//
// It returns an error wrapping ErrHeaderMatrix when a column declares no headers. An empty matrix gives no rows.
func CollapseHeaderMatrix(columns [][]any) ([][]ReportHeader, error) {
	if len(columns) == 0 {
		return [][]ReportHeader{}, nil
	}

	g := &matrixGrid{stacks: make([][]ReportHeader, len(columns)), keys: make([][]mergeKey, len(columns))}

	for i, column := range columns {
		if len(column) == 0 {
			return nil, newError(ErrHeaderMatrix, "Column %d of the header matrix declares no headers", i)
		}

		g.stacks[i] = make([]ReportHeader, len(column))
		g.keys[i] = make([]mergeKey, len(column))

		for level, item := range column {
			g.stacks[i][level] = matrixHeader(item)
			g.keys[i][level] = newMergeKey(g.stacks[i][level])
		}

		g.depth = max(g.depth, len(column))
	}

	return g.collapse(), nil
}

// collapse walks the grid top to bottom, left to right, emitting a header for every position not yet covered and
// growing it as far right and down as the merge paths allow.
func (g *matrixGrid) collapse() [][]ReportHeader {
	width := len(g.stacks)
	covered := make([][]bool, g.depth)

	for r := range covered {
		covered[r] = make([]bool, width)
	}

	merged := make([][]ReportHeader, 0, g.depth)

	for row := range g.depth {
		rowCells := []ReportHeader{}

		for col := 0; col < width; {
			if covered[row][col] {
				col++
				continue
			}

			colspan := 1
			for col+colspan < width && !covered[row][col+colspan] && g.samePath(row, col+colspan, row, col) {
				colspan++
			}

			rowspan := 1
			for row+rowspan < g.depth && g.rowMatches(row+rowspan, col, colspan, row) {
				rowspan++
			}

			for r := row; r < row+rowspan; r++ {
				for c := col; c < col+colspan; c++ {
					covered[r][c] = true
				}
			}

			stack := g.stacks[col]
			header := stack[min(row, len(stack)-1)]
			header.Colspan, header.Rowspan = colspan, rowspan
			rowCells = append(rowCells, header)
			col += colspan
		}

		merged = append(merged, rowCells)
	}

	return merged
}

// rowMatches reports whether every column in [col, col+colspan) at row has the same merge path as the position
// (originRow, col), which is the path of the cell being grown downward.
func (g *matrixGrid) rowMatches(row, col, colspan, originRow int) bool {
	for c := col; c < col+colspan; c++ {
		if !g.samePath(row, c, originRow, col) {
			return false
		}
	}

	return true
}
