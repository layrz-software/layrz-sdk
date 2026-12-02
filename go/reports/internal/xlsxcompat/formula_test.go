package xlsxcompat

import "testing"

// TestPrepareFormula compares against xlsxwriter 3.3.4: the prepared text,
// the array flag (cell type ArrayFormula) and the dynamic flag (atype
// "dynamic").
func TestPrepareFormula(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Formula
	}{
		{"simple", "=1+1", Formula{Text: "1+1"}},
		{"bare equals", "=", Formula{Text: ""}},
		{"array", "{=SUM(A1:A2)}", Formula{Text: "SUM(A1:A2)", Array: true}},
		{"empty array", "{=}", Formula{Text: "", Array: true}},
		{"trailing brace is stripped", "=SUM(A1)}", Formula{Text: "SUM(A1)"}},
		{"standard future function not expanded", "=STDEV.S(A1:A2)", Formula{Text: "STDEV.S(A1:A2)"}},
		{"beta dist type 0", "=BETA.DIST(1,2,3,4)", Formula{Text: "BETA.DIST(1,2,3,4)"}},
		{"unknown function", "=CONCAT(A1,B1)", Formula{Text: "CONCAT(A1,B1)"}},
		{"let is not in the table", "=LET(a,1,a)", Formula{Text: "LET(a,1,a)"}},
		{"type 2 sort", "=SORT(A1:A3)", Formula{Text: "_xlfn._xlws.SORT(A1:A3)", Array: true, Dynamic: true}},
		{"type 2 filter", "=FILTER(A1:A3,B1:B3)", Formula{Text: "_xlfn._xlws.FILTER(A1:A3,B1:B3)", Array: true, Dynamic: true}},
		{"type 1 xlookup", "=XLOOKUP(1,A:A,B:B)", Formula{Text: "_xlfn.XLOOKUP(1,A:A,B:B)", Array: true, Dynamic: true}},
		{"type 1 lambda", "=LAMBDA(x,x)(1)", Formula{Text: "_xlfn.LAMBDA(x,x)(1)", Array: true, Dynamic: true}},
		{"dynamic inside expression", "=1+SORT(A1)", Formula{Text: "1+_xlfn._xlws.SORT(A1)", Array: true, Dynamic: true}},
		{"braces and dynamic", "{=SORT(A1)}", Formula{Text: "_xlfn._xlws.SORT(A1)", Array: true, Dynamic: true}},
		{"already prefixed", "=_xlfn.SORT(A1)", Formula{Text: "_xlfn.SORT(A1)", Array: true, Dynamic: true}},
		{"string literal is skipped", `=IF(A1="SORT(x)",1,2)`, Formula{Text: `IF(A1="SORT(x)",1,2)`}},
		{"string literal with paren", `="UNIQUE("&A1`, Formula{Text: `"UNIQUE("&A1`}},
		{"unterminated string", `="abc`, Formula{Text: `"abc`}},
		{"function after literal", `="a"SORT(1)`, Formula{Text: `"a"_xlfn._xlws.SORT(1)`, Array: true, Dynamic: true}},
		{"lower case is not a function", "=sort(A1)", Formula{Text: "sort(A1)"}},
		{"unicode letter before name", "=éSORT(A1)", Formula{Text: "éSORT(A1)"}},
		{"digit before name", "=1SORT(A1)", Formula{Text: "1SORT(A1)"}},
		{"underscore before name", "=X_SORT(A1)", Formula{Text: "X_SORT(A1)"}},
		{"dot before name", "=A.SORT(A1)", Formula{Text: "A.SORT(A1)"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PrepareFormula(tt.in); got != tt.want {
				t.Errorf("PrepareFormula(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

// TestFormulaFutureTable checks the verbatim copy of FUTURE_FUNCTIONS.
func TestFormulaFutureTable(t *testing.T) {
	counts := map[int]int{}
	for _, kind := range futureFunctions {
		counts[kind]++
	}
	if len(futureFunctions) != 155 || counts[futureStandard] != 126 ||
		counts[futureDynamic] != 27 || counts[futureDynamicWS] != 2 {
		t.Errorf("unexpected table shape: total %d, by type %v", len(futureFunctions), counts)
	}
}
