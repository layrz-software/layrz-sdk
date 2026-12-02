package pyconv

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
)

// Expected values below were produced by CPython (int() and float()).
func TestInt(t *testing.T) {
	tm := time.Now()
	var nilInt *int
	var nilTime *time.Time
	n, s := 9, "12"

	tests := []struct {
		name    string
		in      any
		want    int64
		wantErr error
	}{
		{"nil", nil, 0, ErrType},
		{"time", tm, 0, ErrType},
		{"time pointer", &tm, 0, ErrType},
		{"nil time pointer", nilTime, 0, ErrType},
		{"nil int pointer", nilInt, 0, ErrType},
		{"slice", []int{1}, 0, ErrType},
		{"map", map[string]int{}, 0, ErrType},
		{"true", true, 1, nil},
		{"false", false, 0, nil},
		{"int", 42, 42, nil},
		{"int8", int8(-8), -8, nil},
		{"int16", int16(16), 16, nil},
		{"int32", int32(-32), -32, nil},
		{"int64 min", int64(math.MinInt64), math.MinInt64, nil},
		{"uint", uint(7), 7, nil},
		{"uint8", uint8(8), 8, nil},
		{"uint16", uint16(16), 16, nil},
		{"uint32", uint32(32), 32, nil},
		{"uint64 fits", uint64(math.MaxInt64), math.MaxInt64, nil},
		{"uint64 overflow", uint64(math.MaxInt64) + 1, 0, ErrValue},
		{"int pointer", &n, 9, nil},
		{"string pointer", &s, 12, nil},
		{"float 1.5", 1.5, 1, nil},
		{"float -1.5", -1.5, -1, nil},
		{"float 0.9", 0.9, 0, nil},
		{"float -0.9", -0.9, 0, nil},
		{"float 1e15", 1e15, 1000000000000000, nil},
		{"float 2^62", math.Ldexp(1, 62), 4611686018427387904, nil},
		{"float -2^63", -math.Ldexp(1, 63), math.MinInt64, nil},
		{"float below 2^63", 9.223372036854775e18, 9223372036854774784, nil},
		{"float 2^63", math.Ldexp(1, 63), 0, ErrValue},
		{"float 1e30", 1e30, 0, ErrValue},
		{"float -1e30", -1e30, 0, ErrValue},
		{"float denormal", 5e-324, 0, nil},
		{"float32", float32(2.9), 2, nil},
		{"nan", math.NaN(), 0, ErrValue},
		{"inf", math.Inf(1), 0, ErrType},
		{"-inf", math.Inf(-1), 0, ErrType},
		{"float32 inf", float32(math.Inf(1)), 0, ErrType},
		{"string inf", "inf", 0, ErrValue},
		{"string nan", "nan", 0, ErrValue},
		{"string", "7", 7, nil},
		{"string whitespace", " \t+7\n", 7, nil},
		{"string negative", "-7", -7, nil},
		{"string underscore", "1_0", 10, nil},
		{"string leading zero underscore", "0_7", 7, nil},
		{"string leading zeros", "007", 7, nil},
		{"string max", "9223372036854775807", math.MaxInt64, nil},
		{"string min", "-9223372036854775808", math.MinInt64, nil},
		{"string overflow", "9223372036854775808", 0, ErrValue},
		{"string huge", "99999999999999999999999", 0, ErrValue},
		{"string decimal", "1.5", 0, ErrValue},
		{"string exponent", "1e3", 0, ErrValue},
		{"string double underscore", "1__0", 0, ErrValue},
		{"string leading underscore", "_1", 0, ErrValue},
		{"string trailing underscore", "1_", 0, ErrValue},
		{"string empty", "", 0, ErrValue},
		{"string blank", "  ", 0, ErrValue},
		{"string sign only", "-", 0, ErrValue},
		{"string double sign", "+-1", 0, ErrValue},
		{"string inner space", "- 1", 0, ErrValue},
		{"string text", "abc", 0, ErrValue},
		{"string hex", "0x10", 0, ErrValue},
		{"string non-ascii digit", "٣", 0, ErrValue},
		{"json int", json.Number("12"), 12, nil},
		{"json negative", json.Number("-3"), -3, nil},
		{"json float", json.Number("1.9"), 1, nil},
		{"json exponent", json.Number("1e2"), 100, nil},
		{"json big", json.Number("99999999999999999999"), 0, ErrValue},
		{"json huge float", json.Number("1e999"), 0, ErrType},
		{"json invalid", json.Number("x"), 0, ErrValue},
		{"json invalid float", json.Number("x.5"), 0, ErrValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Int(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Int(%#v) error = %v, want %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Int(%#v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestFloat(t *testing.T) {
	tm := time.Now()
	var nilFloat *float64
	f, s := 2.5, "3.5"

	tests := []struct {
		name    string
		in      any
		want    float64
		wantErr error
	}{
		{"nil", nil, 0, ErrType},
		{"time", tm, 0, ErrType},
		{"time pointer", &tm, 0, ErrType},
		{"nil float pointer", nilFloat, 0, ErrType},
		{"slice", []float64{1}, 0, ErrType},
		{"map", map[string]float64{}, 0, ErrType},
		{"true", true, 1, nil},
		{"false", false, 0, nil},
		{"int", 3, 3, nil},
		{"int8", int8(-8), -8, nil},
		{"uint64 max", uint64(math.MaxUint64), 18446744073709551615, nil},
		{"float32", float32(0.5), 0.5, nil},
		{"float64", 0.25, 0.25, nil},
		{"float pointer", &f, 2.5, nil},
		{"string pointer", &s, 3.5, nil},
		{"string", "1.5", 1.5, nil},
		{"string int", "7", 7, nil},
		{"string whitespace", " \n-2.5\t", -2.5, nil},
		{"string plus", "+2", 2, nil},
		{"string exponent", "1e5", 100000, nil},
		{"string upper exponent", "1E-2", 0.01, nil},
		{"string exponent sign", "2e+2", 200, nil},
		{"string leading dot", ".5", 0.5, nil},
		{"string trailing dot", "5.", 5, nil},
		{"string underscores", "1_0.5", 10.5, nil},
		{"string fraction underscores", "1.0_1", 1.01, nil},
		{"string exponent underscore", "1e1_0", 1e10, nil},
		{"string overflow", "1e999", math.Inf(1), nil},
		{"string negative overflow", "-1e999", math.Inf(-1), nil},
		{"string inf", "inf", math.Inf(1), nil},
		{"string Infinity", "-Infinity", math.Inf(-1), nil},
		{"string INF mixed", " +InF ", math.Inf(1), nil},
		{"string nan", "NaN", math.NaN(), nil},
		{"string plus nan", "+nan", math.NaN(), nil},
		{"string negative zero", "-0", math.Copysign(0, -1), nil},
		{"string empty", "", 0, ErrValue},
		{"string dot", ".", 0, ErrValue},
		{"string text", "abc", 0, ErrValue},
		{"string hex float", "0x1p3", 0, ErrValue},
		{"string hex", "0x10", 0, ErrValue},
		{"string partial keyword", "infin", 0, ErrValue},
		{"string inner space", "- 1", 0, ErrValue},
		{"string double underscore", "1__0", 0, ErrValue},
		{"string underscore before exponent", "1_e5", 0, ErrValue},
		{"string underscore after exponent", "1e_5", 0, ErrValue},
		{"string trailing underscore", "1.5_", 0, ErrValue},
		{"string leading underscore", "_1.5", 0, ErrValue},
		{"string underscore around dot", "1_.5", 0, ErrValue},
		{"string missing exponent", "1e", 0, ErrValue},
		{"string exponent sign only", "1e+", 0, ErrValue},
		{"string double dot", "1.2.3", 0, ErrValue},
		{"string double exponent", "1e2e3", 0, ErrValue},
		{"string non-ascii digit", "٣", 0, ErrValue},
		{"json int", json.Number("12"), 12, nil},
		{"json float", json.Number("1.25"), 1.25, nil},
		{"json exponent", json.Number("2e3"), 2000, nil},
		{"json invalid", json.Number("x"), 0, ErrValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Float(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Float(%#v) error = %v, want %v", tt.in, err, tt.wantErr)
			}
			if math.IsNaN(tt.want) {
				if !math.IsNaN(got) {
					t.Errorf("Float(%#v) = %v, want NaN", tt.in, got)
				}
				return
			}
			if got != tt.want || math.Signbit(got) != math.Signbit(tt.want) {
				t.Errorf("Float(%#v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
