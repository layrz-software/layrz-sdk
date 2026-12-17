package entities

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// goldenCase is one record of a golden fixture generated from Python layrz_sdk 4.2.11.
type goldenCase struct {
	Name             string          `json:"name"`
	Input            json.RawMessage `json:"input"`
	Ok               bool            `json:"ok"`
	Output           json.RawMessage `json:"output"`
	Error            *string         `json:"error"`
	Nondeterministic []string        `json:"nondeterministic_fields"`
}

// loadGolden reads testdata/parity/<group>.golden.json.
func loadGolden(t *testing.T, group string) []goldenCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "parity", group+".golden.json"))
	if err != nil {
		t.Fatalf("read golden %s: %v", group, err)
	}
	var cases []goldenCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("decode golden %s: %v", group, err)
	}
	if len(cases) == 0 {
		t.Fatalf("golden %s is empty", group)
	}
	return cases
}

// decodeNumber decodes JSON preserving number literals as json.Number, the way the Kafka
// consumer is expected to decode telemetry.
func decodeNumber(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// decodeMap decodes a JSON object with UseNumber into a map.
func decodeMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	v, err := decodeNumber(raw)
	if err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("expected a JSON object, got %T", v)
	}
	return m
}

// toGeneric marshals a Go value and decodes it back with UseNumber for semantic comparison.
func toGeneric(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return decodeNumber(raw)
}

// numbersEqual compares two JSON number literals: exactly when both are integral, otherwise with
// the given relative tolerance (absolute when the magnitudes are below one).
func numbersEqual(want, got json.Number, tol float64) bool {
	if isIntegralLiteral(want.String()) && isIntegralLiteral(got.String()) {
		a, okA := new(big.Int).SetString(want.String(), 10)
		b, okB := new(big.Int).SetString(got.String(), 10)
		return okA && okB && a.Cmp(b) == 0
	}
	a, errA := want.Float64()
	b, errB := got.Float64()
	if errA != nil || errB != nil {
		return false
	}
	return math.Abs(a-b) <= tol*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

// compareOptions tunes compareJSON.
type compareOptions struct {
	// tol is the numeric tolerance applied to non-integral numbers.
	tol float64
	// ignore holds dotted paths that are skipped entirely.
	ignore map[string]bool
	// tolByPath overrides tol for the exact dotted paths listed.
	tolByPath map[string]float64
	// text additionally requires the number token text to be identical (Python repr: 0.0, 19.0,
	// 1e-05), except for the paths in textLoose.
	text bool
	// textLoose lists the dotted paths whose number text is only compared numerically.
	textLoose map[string]bool
	// normalizeWant, when set, rewrites the decoded Python expectation before comparing.
	normalizeWant func(any) any
}

// compareJSON compares two generic JSON trees semantically. Key sets must match exactly (minus
// ignored paths) and numbers are compared numerically.
func compareJSON(path string, want, got any, opts compareOptions) []string {
	if opts.ignore[path] {
		return nil
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return []string{fmt.Sprintf("%s: want object, got %T", path, got)}
		}
		var diffs []string
		for _, k := range sortedKeys(w) {
			childPath := joinPath(path, k)
			if opts.ignore[childPath] {
				continue
			}
			gv, present := g[k]
			if !present {
				diffs = append(diffs, fmt.Sprintf("%s: missing key", childPath))
				continue
			}
			diffs = append(diffs, compareJSON(childPath, w[k], gv, opts)...)
		}
		for _, k := range sortedKeys(g) {
			childPath := joinPath(path, k)
			if _, present := w[k]; !present && !opts.ignore[childPath] {
				diffs = append(diffs, fmt.Sprintf("%s: unexpected key", childPath))
			}
		}
		return diffs
	case []any:
		g, ok := got.([]any)
		if !ok {
			return []string{fmt.Sprintf("%s: want array, got %T", path, got)}
		}
		if len(w) != len(g) {
			return []string{fmt.Sprintf("%s: want %d elements, got %d", path, len(w), len(g))}
		}
		var diffs []string
		for i := range w {
			diffs = append(diffs, compareJSON(fmt.Sprintf("%s[%d]", path, i), w[i], g[i], opts)...)
		}
		return diffs
	case json.Number:
		g, ok := got.(json.Number)
		if !ok {
			return []string{fmt.Sprintf("%s: want number %s, got %T(%v)", path, w, got, got)}
		}
		tol := opts.tol
		if override, has := opts.tolByPath[path]; has {
			tol = override
		}
		if !numbersEqual(w, g, tol) {
			return []string{fmt.Sprintf("%s: want %s, got %s", path, w, g)}
		}
		if opts.text && !opts.textLoose[path] && w.String() != g.String() {
			return []string{fmt.Sprintf("%s: number text differs: want %s, got %s", path, w, g)}
		}
		return nil
	default:
		if fmt.Sprintf("%T:%v", want, want) != fmt.Sprintf("%T:%v", got, got) {
			return []string{fmt.Sprintf("%s: want %T(%v), got %T(%v)", path, want, want, got, got)}
		}
		return nil
	}
}

// sortedKeys returns the map keys in a deterministic order.
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// joinPath appends a key to a dotted path.
func joinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// lookup walks a dotted path through generic JSON maps.
func lookup(v any, path string) (any, bool) {
	cur := v
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[part]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

// divergence documents a known, deliberate difference between Go and Python 4.2.11 together with
// an assertion proving that Go really behaves the stated way.
type divergence struct {
	// reason is a one-line description of the difference.
	reason string
	// check asserts the Go behaviour for the case.
	check func(t *testing.T, got any, err error)
}

// goErrors asserts that Go rejects the input although Python accepted it.
func goErrors(reason string) divergence {
	return divergence{reason: reason, check: func(t *testing.T, _ any, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("divergence %q: expected Go to return an error", reason)
		}
	}}
}

// goAccepts asserts that Go accepts the input (no error) although Python rejected it, then runs
// the optional extra check on the produced value.
func goAccepts(reason string, extra func(t *testing.T, got any)) divergence {
	return divergence{reason: reason, check: func(t *testing.T, got any, err error) {
		t.Helper()
		if err != nil {
			t.Errorf("divergence %q: expected Go to succeed, got %v", reason, err)
			return
		}
		if extra != nil {
			extra(t, got)
		}
	}}
}

// expectAt asserts that the generic value at the dotted path equals the JSON literal.
func expectAt(t *testing.T, got any, path, literal string) {
	t.Helper()
	val, ok := lookup(got, path)
	if !ok {
		t.Errorf("path %s not found", path)
		return
	}
	want, err := decodeNumber([]byte(literal))
	if err != nil {
		t.Fatalf("bad literal %s: %v", literal, err)
	}
	if diffs := compareJSON(path, want, val, compareOptions{tol: 1e-12}); len(diffs) > 0 {
		t.Errorf("%s", strings.Join(diffs, "; "))
	}
}

// parityRunner turns a fixture input into the Go output record, or an error.
type parityRunner func(t *testing.T, input json.RawMessage) (any, error)

// runParityGroup runs every case of a golden group through the runner. Cases listed in
// divergences are checked against their documented Go behaviour instead of Python's, and each
// divergence key must be hit so the list cannot rot.
func runParityGroup(t *testing.T, group string, run parityRunner, opts compareOptions, divergences map[string]divergence) {
	t.Helper()
	seen := map[string]bool{}
	for _, c := range loadGolden(t, group) {
		key := group + "/" + c.Name
		t.Run(c.Name, func(t *testing.T) {
			got, err := run(t, c.Input)
			if div, known := divergences[key]; known {
				seen[key] = true
				div.check(t, got, err)
				return
			}
			if !c.Ok {
				if err == nil {
					t.Fatalf("Python failed (%s) but Go succeeded: %v", *c.Error, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Python succeeded but Go failed: %v", err)
			}
			want, derr := decodeNumber(c.Output)
			if derr != nil {
				t.Fatalf("decode expected output: %v", derr)
			}
			if opts.normalizeWant != nil {
				want = opts.normalizeWant(want)
			}
			caseOpts := opts
			caseOpts.ignore = map[string]bool{}
			for k := range opts.ignore {
				caseOpts.ignore[k] = true
			}
			for _, field := range c.Nondeterministic {
				caseOpts.ignore[field] = true
				caseOpts.ignore["dump."+field] = true
			}
			if diffs := compareJSON("", want, got, caseOpts); len(diffs) > 0 {
				t.Fatalf("mismatch with Python output:\n  %s", strings.Join(diffs, "\n  "))
			}
		})
	}
	for key := range divergences {
		if strings.HasPrefix(key, group+"/") && !seen[key] {
			t.Errorf("knownDivergences entry %q matches no fixture case", key)
		}
	}
}
