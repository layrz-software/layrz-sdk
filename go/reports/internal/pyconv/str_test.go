package pyconv

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

// Expected values below were produced by CPython (repr/str).
func TestFormatFloat(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{0.0, "0.0"},
		{math.Copysign(0, -1), "-0.0"},
		{1.0, "1.0"},
		{-1.0, "-1.0"},
		{0.1, "0.1"},
		{math.Nextafter(0.3, 1), "0.30000000000000004"},
		{1.5, "1.5"},
		{100.0, "100.0"},
		{123456789012345.0, "123456789012345.0"},
		{1e15, "1000000000000000.0"},
		{9999999999999998.0, "9999999999999998.0"},
		{1e16, "1e+16"},
		{1.5e16, "1.5e+16"},
		{1.2345e22, "1.2345e+22"},
		{1e22, "1e+22"},
		{1e21, "1e+21"},
		{1e100, "1e+100"},
		{0.0001, "0.0001"},
		{0.00012345, "0.00012345"},
		{0.00001, "1e-05"},
		{1.5e-05, "1.5e-05"},
		{5e-05, "5e-05"},
		{1e-7, "1e-07"},
		{5e-324, "5e-324"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
		{math.Inf(1), "inf"},
		{math.Inf(-1), "-inf"},
		{math.NaN(), "nan"},
		{2.5, "2.5"},
		{1.0 / 3, "0.3333333333333333"},
		{123456.789, "123456.789"},
		{12345678901234567890.0, "1.2345678901234567e+19"},
		{100000000000000.5, "100000000000000.5"},
	}
	for _, tt := range tests {
		if got := FormatFloat(tt.in); got != tt.want {
			t.Errorf("FormatFloat(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestStr(t *testing.T) {
	tm := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	micro := time.Date(2024, 1, 2, 3, 4, 5, 123456000, time.FixedZone("", -(5*3600+30*60)))
	secOff := time.Date(2024, 12, 31, 23, 59, 59, 1000, time.FixedZone("", 5*3600+45*60+30))
	early := time.Date(5, 1, 2, 3, 4, 5, 0, time.UTC)
	var nilTime *time.Time
	var nilInt *int
	n := 7
	var nilSlice []int

	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "None"},
		{"true", true, "True"},
		{"false", false, "False"},
		{"string", "héllo", "héllo"},
		{"empty string", "", ""},
		{"int", 42, "42"},
		{"negative int8", int8(-8), "-8"},
		{"int16", int16(300), "300"},
		{"int32", int32(-70000), "-70000"},
		{"int64 min", int64(math.MinInt64), "-9223372036854775808"},
		{"uint", uint(5), "5"},
		{"uint8", uint8(255), "255"},
		{"uint16", uint16(65535), "65535"},
		{"uint32", uint32(4294967295), "4294967295"},
		{"uint64 max", uint64(math.MaxUint64), "18446744073709551615"},
		{"float64", math.Nextafter(0.3, 1), "0.30000000000000004"},
		{"float64 integral", 1.0, "1.0"},
		{"float32 widened", float32(0.1), "0.10000000149011612"},
		{"float32 integral", float32(2), "2.0"},
		{"json int", json.Number("12"), "12"},
		{"json negative zero int", json.Number("-0"), "0"},
		{"json big int", json.Number("123456789012345678901234567890"), "123456789012345678901234567890"},
		{"json float", json.Number("1.50"), "1.5"},
		{"json exponent", json.Number("1e2"), "100.0"},
		{"json small", json.Number("0.00001"), "1e-05"},
		{"json overflow", json.Number("1e999"), "inf"},
		{"json invalid", json.Number("abc"), "abc"},
		{"json invalid float", json.Number("1.x"), "1.x"},
		{"time utc", tm, "2024-01-02 03:04:05+00:00"},
		{"time micro negative offset", micro, "2024-01-02 03:04:05.123456-05:30"},
		{"time seconds offset", secOff, "2024-12-31 23:59:59.000001+05:45:30"},
		{"time padded year", early, "0005-01-02 03:04:05+00:00"},
		{"time pointer", &tm, "2024-01-02 03:04:05+00:00"},
		{"nil time pointer", nilTime, "None"},
		{"nil int pointer", nilInt, "None"},
		{"int pointer", &n, "7"},
		{"slice", []int{1, 2}, "[1 2]"},
		{"nil slice", nilSlice, "[]"},
		{"map", map[string]int{"a": 1}, "map[a:1]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Str(tt.in); got != tt.want {
				t.Errorf("Str(%#v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
