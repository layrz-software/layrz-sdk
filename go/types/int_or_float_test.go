package types

import (
	"encoding/json"
	"testing"
)

func TestIntOrFloatKeepsKind(t *testing.T) {
	t.Log("Running tests for IntOrFloat")
	for input, want := range map[string]string{"40": "40", "-40": "-40", "40.0": "40.0", "125.5": "125.5", "1e-05": "1e-05"} {
		var n IntOrFloat
		if err := json.Unmarshal([]byte(input), &n); err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		out, err := json.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != want {
			t.Errorf("%s round-trips to %s, want %s", input, out, want)
		}
	}
	if NewInt(3).Float64() != 3 || NewFloat(2.5).Float64() != 2.5 {
		t.Error("Float64 conversion broken")
	}
}
