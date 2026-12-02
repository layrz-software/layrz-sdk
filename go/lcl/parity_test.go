package lcl

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// parityCase is one fixture entry with its context dictionaries resolved.
type parityCase struct {
	raw *Dict
	in  Input
}

// loadParityCases reads the fixtures generated from the frozen Python reference engine.
func loadParityCases(t *testing.T) []parityCase {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "parity", "cases.json"))
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	root, err := DecodeJSON(data)
	if err != nil {
		t.Fatalf("decode fixtures: %v", err)
	}
	doc := root.(*Dict)
	ctxs, _ := doc.Get("contexts")
	list, _ := doc.Get("cases")
	items := list.(*List).Items
	cases := make([]parityCase, 0, len(items))
	for _, it := range items {
		c := it.(*Dict)
		script, _ := c.Get("script")
		version, _ := c.Get("sdk_version")
		in := Input{Script: script.(string), SDKVersion: version.(string)}
		if name, ok := c.Get("context"); ok {
			cv, _ := ctxs.(*Dict).Get(name.(string))
			cd := cv.(*Dict)
			field := func(k string) *Dict {
				v, _ := cd.Get(k)
				return v.(*Dict)
			}
			in.Payload, in.Sensors, in.PreviousSensors = field("payload"), field("sensors"), field("previous_sensors")
			in.AssetConstants, in.CustomFields = field("asset_constants"), field("custom_fields")
		}
		cases = append(cases, parityCase{raw: c, in: in})
	}
	return cases
}

func TestParityFixtures(t *testing.T) {
	cases := loadParityCases(t)
	if len(cases) < 10000 {
		t.Fatalf("expected a broad corpus, got %d cases", len(cases))
	}
	failures := 0
	for _, pc := range cases {
		c := pc.raw
		id, _ := c.Get("id")
		script := pc.in.Script
		got := New(pc.in).Perform()
		if shape, ok := c.Get("nondeterministic"); ok {
			if err := checkShape(got, shape.(*Dict)); err != nil {
				failures++
				t.Errorf("case %v %q: %v (got %s)", id, script, err, got)
			}
			continue
		}
		want, _ := c.Get("expected")
		if got != want.(string) {
			failures++
			t.Errorf("case %v %q:\n  want %s\n  got  %s", id, script, want, got)
		}
	}
	t.Logf("%d cases, %d failures", len(cases), failures)
}

// checkShape validates the output of a nondeterministic case against its declared shape.
func checkShape(got string, shape *Dict) error {
	v, err := DecodeJSON([]byte(got))
	if err != nil {
		return fmt.Errorf("result is not JSON: %w", err)
	}
	kind, _ := shape.Get("shape")
	switch kind {
	case "bool":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("want bool, got %T", v)
		}
	case "float":
		f, ok := v.(float64)
		if !ok {
			return fmt.Errorf("want float, got %T", v)
		}
		return checkBounds(shape, f, nil)
	case "int":
		i, ok := v.(*big.Int)
		if !ok {
			return fmt.Errorf("want int, got %T", v)
		}
		return checkBounds(shape, 0, i)
	case "date":
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("want string, got %T", v)
		}
		if _, err := time.Parse("2006_01_02", s); err != nil {
			return fmt.Errorf("not a date: %w", err)
		}
	default:
		return fmt.Errorf("unknown shape %v", kind)
	}
	return nil
}

func checkBounds(shape *Dict, f float64, i *big.Int) error {
	if lo, ok := shape.Get("min"); ok {
		if i != nil {
			if i.Cmp(toBig(lo)) < 0 {
				return fmt.Errorf("%s below minimum %v", i, lo)
			}
		} else if c, _ := cmpNumbers(f, lo); c < 0 {
			return fmt.Errorf("%v below minimum %v", f, lo)
		}
	}
	if hi, ok := shape.Get("max"); ok {
		if i != nil {
			if i.Cmp(toBig(hi)) > 0 {
				return fmt.Errorf("%s above maximum %v", i, hi)
			}
		} else if c, _ := cmpNumbers(f, hi); c > 0 {
			return fmt.Errorf("%v above maximum %v", f, hi)
		}
	}
	return nil
}
