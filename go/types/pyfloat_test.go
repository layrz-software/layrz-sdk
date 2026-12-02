package types

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestFormatPyFloat(t *testing.T) {
	t.Log("Running tests for FormatPyFloat against Python repr(float)")
	cases := map[float64]string{
		19.4326:                     "19.4326",
		-99.1332:                    "-99.1332",
		1e-05:                       "1e-05",
		-1e-05:                      "-1e-05",
		0.0001:                      "0.0001",
		1.5e-07:                     "1.5e-07",
		1e21:                        "1e+21",
		1e16:                        "1e+16",
		1e15:                        "1000000000000000.0",
		123456789012345680:          "1.2345678901234568e+17",
		19:                          "19.0",
		-99:                         "-99.0",
		0:                           "0.0",
		2240.5:                      "2240.5",
		19.123456789012344:          "19.123456789012344",
		-99.12345678901234:          "-99.12345678901234",
		0.5:                         "0.5",
		100:                         "100.0",
		math.MaxFloat64:             "1.7976931348623157e+308",
		math.SmallestNonzeroFloat64: "5e-324",
	}
	for in, want := range cases {
		if got := FormatPyFloat(in); got != want {
			t.Errorf("FormatPyFloat(%v) = %q, want %q", in, got, want)
		}
	}
	if got := FormatPyFloat(math.Copysign(0, -1)); got != "-0.0" {
		t.Errorf("FormatPyFloat(-0) = %q", got)
	}
	if got := FormatPyFloat(math.Inf(1)); got != "inf" {
		t.Errorf("FormatPyFloat(+Inf) = %q", got)
	}
}

func TestPyFloatMarshal(t *testing.T) {
	t.Log("Running tests for PyFloat, PyValue and the Duration/UnixTime JSON text")
	got, err := json.Marshal(PyValue(map[string]any{
		"a": 0.0, "b": 19.0, "c": 1e-05, "d": 1e21, "n": json.Number("7"), "i": int64(3),
		"nested": []any{1.0, map[string]any{"x": 2.5}}, "s": "t", "nil": nil,
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":0.0,"b":19.0,"c":1e-05,"d":1e+21,"i":3,"n":7,"nested":[1.0,{"x":2.5}],"nil":null,"s":"t"}`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}

	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := json.Marshal(PyFloat(bad)); err == nil {
			t.Errorf("PyFloat(%v) must fail to marshal", bad)
		}
	}

	if out, _ := json.Marshal(Duration(0)); string(out) != "0.0" {
		t.Errorf("Duration(0) = %s", out)
	}
	if out, _ := json.Marshal(Duration(1500 * time.Millisecond)); string(out) != "1.5" {
		t.Errorf("Duration(1.5s) = %s", out)
	}
	if out, _ := json.Marshal(UnixTime{Time: time.UnixMicro(1700000000123456)}); string(out) != "1700000000.123456" {
		t.Errorf("UnixTime = %s", out)
	}
}
