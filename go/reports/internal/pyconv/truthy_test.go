package pyconv

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestTruthy(t *testing.T) {
	var nilTime *time.Time
	var nilInt *int
	zero, one := 0, 1
	tm := time.Time{}

	tests := []struct {
		name string
		in   any
		want bool
	}{
		{"nil", nil, false},
		{"true", true, true},
		{"false", false, false},
		{"empty string", "", false},
		{"zero string", "0", true},
		{"false string", "False", true},
		{"space string", " ", true},
		{"int zero", 0, false},
		{"int", -3, true},
		{"int8 zero", int8(0), false},
		{"int16", int16(1), true},
		{"int32 zero", int32(0), false},
		{"int64", int64(5), true},
		{"uint zero", uint(0), false},
		{"uint8", uint8(1), true},
		{"uint16 zero", uint16(0), false},
		{"uint32", uint32(1), true},
		{"uint64 zero", uint64(0), false},
		{"uint64 max", uint64(math.MaxUint64), true},
		{"float zero", 0.0, false},
		{"float negative zero", math.Copysign(0, -1), false},
		{"float", 0.5, true},
		{"float32 zero", float32(0), false},
		{"float32", float32(1), true},
		{"nan", math.NaN(), true},
		{"inf", math.Inf(-1), true},
		{"json int zero", json.Number("0"), false},
		{"json negative zero", json.Number("-0"), false},
		{"json int", json.Number("12"), true},
		{"json float zero", json.Number("0.0"), false},
		{"json exponent zero", json.Number("0e5"), false},
		{"json float", json.Number("0.1"), true},
		{"json invalid", json.Number("x"), true},
		{"json invalid float", json.Number("x.y"), true},
		{"zero time", tm, true},
		{"time pointer", &tm, true},
		{"nil time pointer", nilTime, false},
		{"nil int pointer", nilInt, false},
		{"pointer to zero", &zero, false},
		{"pointer to one", &one, true},
		{"empty slice", []int{}, false},
		{"nil slice", []string(nil), false},
		{"slice", []int{0}, true},
		{"empty map", map[string]int{}, false},
		{"map", map[string]int{"a": 0}, true},
		{"empty array", [0]int{}, false},
		{"array", [1]int{0}, true},
		{"struct", struct{}{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Truthy(tt.in); got != tt.want {
				t.Errorf("Truthy(%#v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
