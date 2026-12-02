package reports

import (
	"encoding/json"
	"testing"
	"time"
)

// TestQuoteMatchesPythonRepr checks quote against the output of Python's repr, which was obtained with CPython.
func TestQuoteMatchesPythonRepr(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"plain", "Asset", `'Asset'`},
		{"empty", "", `''`},
		{"single quote only", "it's", `"it's"`},
		{"double quote only", `a"b`, `'a"b'`},
		{"both quotes", `a'b"c`, `'a\'b"c'`},
		{"tab", "tab\t", `'tab\t'`},
		{"newline", "nl\n", `'nl\n'`},
		{"carriage return", "a\rb", `'a\rb'`},
		{"backslash", `back\`, `'back\\'`},
		{"latin letter", "é", `'é'`},
		{"cjk", "日本", `'日本'`},
		{"nul", "\x00", `'\x00'`},
		{"del", "\x7f", `'\x7f'`},
		{"escape", "\x1b", `'\x1b'`},
		{"zero width space", "\u200b", `'\u200b'`},
		{"no-break space", "\u00a0", `'\xa0'`},
		{"line separator", "a\u2028b", `'a\u2028b'`},
		{"emoji", "\U0001F600", "'\U0001F600'"},
		{"tag character", "\U000e0001", `'\U000e0001'`},
		{"unassigned", "\u0378", `'\u0378'`},
		{"nil", nil, "None"},
		{"true", true, "True"},
		{"false", false, "False"},
		{"int", 7, "7"},
		{"float", 1.0, "1.0"},
		{"small float", 0.00001, "1e-05"},
		{"json int", json.Number("12"), "12"},
		{"json float", json.Number("1.50"), "1.5"},
		{"nil pointer", (*int)(nil), "None"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := quote(tc.in); got != tc.want {
				t.Errorf("quote(%#v) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestQuoteRendersTimeLikeStr(t *testing.T) {
	got := quote(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC))
	if got != "2024-01-02 03:04:05+00:00" {
		t.Errorf("quote(time) = %s", got)
	}
}

func TestErrorsKeepPythonWording(t *testing.T) {
	cases := []struct {
		name string
		rows [][]ReportHeader
		want string
	}{
		{
			"rowspan overflow", [][]ReportHeader{{modelHdrSpan("A", 1, 3)}},
			`Header 'A' on header row 0 declares rowspan=3, but the header block only has 1 row(s)`,
		},
		{
			"rowspan overflow with a quote", [][]ReportHeader{{modelHdrSpan("it's", 1, 3)}},
			`Header "it's" on header row 0 declares rowspan=3, but the header block only has 1 row(s)`,
		},
		{
			"rowspan overflow none", [][]ReportHeader{{modelHdrSpan(nil, 1, 3)}},
			`Header None on header row 0 declares rowspan=3, but the header block only has 1 row(s)`,
		},
		{
			"rowspan overflow float", [][]ReportHeader{{modelHdrSpan(1.0, 1, 3)}},
			`Header 1.0 on header row 0 declares rowspan=3, but the header block only has 1 row(s)`,
		},
		{
			"rowspan overflow bool", [][]ReportHeader{{modelHdrSpan(true, 1, 3)}},
			`Header True on header row 0 declares rowspan=3, but the header block only has 1 row(s)`,
		},
		{
			"hole", [][]ReportHeader{{modelHdrSpan("a", 2, 1), modelHdr("b")}, {modelHdr("c")}},
			`Header grid leaves a hole at row 1, column 1; every cell of the header block must be covered exactly once`,
		},
		{
			"overlap", [][]ReportHeader{{modelHdr("a"), modelHdrSpan("b", 1, 2)}, {modelHdrSpan("c", 2, 1)}},
			`Header 'c' on header row 1 overlaps 'b' at cell (1, 1)`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := LayoutHeaderGrid(tc.rows)
			if err == nil || err.Error() != tc.want {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
