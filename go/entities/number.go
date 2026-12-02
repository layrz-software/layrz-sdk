package entities

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// toFloat64 converts the numeric types found in decoded JSON maps to *float64.
// It accepts float and integer kinds plus json.Number; bool and every other type yield nil.
func toFloat64(v any) *float64 {
	var f float64
	switch n := v.(type) {
	case float64:
		f = n
	case float32:
		f = float64(n)
	case int:
		f = float64(n)
	case int8:
		f = float64(n)
	case int16:
		f = float64(n)
	case int32:
		f = float64(n)
	case int64:
		f = float64(n)
	case uint:
		f = float64(n)
	case uint8:
		f = float64(n)
	case uint16:
		f = float64(n)
	case uint32:
		f = float64(n)
	case uint64:
		f = float64(n)
	case json.Number:
		parsed, err := n.Float64()
		if err != nil {
			return nil
		}
		f = parsed
	default:
		return nil
	}
	return &f
}

// isIntegralLiteral reports whether a JSON number literal has no fraction or exponent,
// i.e. whether Python's json module would decode it as int rather than float.
func isIntegralLiteral(literal string) bool {
	return !strings.ContainsAny(literal, ".eE")
}

// positionValue normalizes a raw telemetry value for the position map, mirroring Python's
// isinstance(value, (float, int)) filter while preserving the int/float distinction:
// integral-typed inputs (Go integer kinds and integral json.Number literals) become int64,
// everything else numeric becomes float64. Bool and non-numeric values are rejected.
func positionValue(v any) (any, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint8:
		return int64(n), true
	case uint16:
		return int64(n), true
	case uint32:
		return int64(n), true
	case json.Number:
		if isIntegralLiteral(n.String()) {
			if i, err := n.Int64(); err == nil {
				return i, true
			}
		}
	}
	if f := toFloat64(v); f != nil {
		return *f, true
	}
	return nil, false
}

// pyNumberRepr renders a position value like Python's str() does inside an f-string:
// integers as plain decimals and floats using repr formatting.
func pyNumberRepr(v any) string {
	if normalized, ok := positionValue(v); ok {
		if i, isInt := normalized.(int64); isInt {
			return strconv.FormatInt(i, 10)
		}
		return types.FormatPyFloat(normalized.(float64))
	}
	return fmt.Sprint(v)
}

// pointWKT formats a WKT point exactly like Python's f'POINT({longitude} {latitude})'.
func pointWKT(longitude, latitude any) string {
	return "POINT(" + pyNumberRepr(longitude) + " " + pyNumberRepr(latitude) + ")"
}

// pyMap returns a copy of m in which every float64 is a types.PyFloat, recursively, so the JSON
// encoder writes it with Python repr formatting.
func pyMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return types.PyValue(m).(map[string]any)
}
