package entities

import (
	"encoding/json"
	"math"
	"testing"
)

func TestPyFloatRepr(t *testing.T) {
	t.Log("Running tests for pyFloatRepr against Python repr(float)")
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
		if got := pyFloatRepr(in); got != want {
			t.Errorf("pyFloatRepr(%v) = %q, want %q", in, got, want)
		}
	}
	if got := pyFloatRepr(math.Copysign(0, -1)); got != "-0.0" {
		t.Errorf("pyFloatRepr(-0) = %q", got)
	}
	if got := pyFloatRepr(math.Inf(1)); got != "inf" {
		t.Errorf("pyFloatRepr(+Inf) = %q", got)
	}
}

func TestPointGisFormatting(t *testing.T) {
	t.Log("Running tests for PointGis Python-compatible formatting")
	cases := []struct {
		name     string
		lat, lon any
		want     string
	}{
		{"floats", float64(19.4326), float64(-99.1332), "POINT(-99.1332 19.4326)"},
		{"ints", int64(19), int64(-99), "POINT(-99 19)"},
		{"zero ints", int64(0), int64(0), "POINT(0 0)"},
		{"integral float keeps .0", float64(19), float64(-99), "POINT(-99.0 19.0)"},
		{"scientific", float64(1e21), float64(1.5e-07), "POINT(1.5e-07 1e+21)"},
		{"json numbers", json.Number("19"), json.Number("-99.5"), "POINT(-99.5 19)"},
	}
	for _, c := range cases {
		msg := DeviceMessage{Position: map[string]any{"latitude": c.lat, "longitude": c.lon}}
		got := msg.PointGis()
		if got == nil || *got != c.want {
			t.Errorf("%s: PointGis = %v, want %q", c.name, got, c.want)
		}
	}
}

func TestPositionValue(t *testing.T) {
	t.Log("Running tests for positionValue int/float preservation")
	cases := []struct {
		in      any
		want    any
		numeric bool
	}{
		{json.Number("11"), int64(11), true},
		{json.Number("-7"), int64(-7), true},
		{json.Number("42.5"), 42.5, true},
		{json.Number("1e3"), 1000.0, true},
		{json.Number("1.0"), 1.0, true},
		{int(5), int64(5), true},
		{int64(5), int64(5), true},
		{float64(5), 5.0, true},
		{float32(0.5), 0.5, true},
		{true, nil, false},
		{false, nil, false},
		{"19.4", nil, false},
		{nil, nil, false},
		{[]any{1}, nil, false},
	}
	for _, c := range cases {
		got, ok := positionValue(c.in)
		if ok != c.numeric || got != c.want {
			t.Errorf("positionValue(%#v) = (%#v, %v), want (%#v, %v)", c.in, got, ok, c.want, c.numeric)
		}
	}
}
