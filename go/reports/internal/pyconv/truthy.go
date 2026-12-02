package pyconv

import (
	"encoding/json"
	"math/big"
	"reflect"
	"strings"
	"time"
)

// Truthy reports the Python truthiness of v: nil, false, numeric zero
// (including -0.0), the empty string and empty slices, arrays and maps are
// false; everything else (including NaN, "0" and any time) is true.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float32:
		return x != 0
	case float64:
		return x != 0
	case json.Number:
		return numberTruthy(x)
	case time.Time:
		return true
	case *time.Time:
		return x != nil
	}
	if n, ok := intValue(v); ok {
		return n.Sign() != 0
	}
	return reflectTruthy(v)
}

// numberTruthy applies Python truthiness to a json.Number, which stands for
// an int when it has no fraction or exponent and for a float otherwise.
func numberTruthy(n json.Number) bool {
	s := string(n)
	if !strings.ContainsAny(s, ".eE") {
		b, ok := new(big.Int).SetString(s, 10)
		return !ok || b.Sign() != 0
	}
	f, err := Float(n)
	return err != nil || f != 0
}

// reflectTruthy handles pointers and containers that the type switch in
// Truthy does not cover.
func reflectTruthy(v any) bool {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return false
		}
		return Truthy(rv.Elem().Interface())
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Chan:
		return rv.Len() > 0
	default:
		return true
	}
}

// intValue converts any Go integer type to a big.Int. The boolean is false
// when v is not an integer.
func intValue(v any) (*big.Int, bool) {
	switch x := v.(type) {
	case int:
		return big.NewInt(int64(x)), true
	case int8:
		return big.NewInt(int64(x)), true
	case int16:
		return big.NewInt(int64(x)), true
	case int32:
		return big.NewInt(int64(x)), true
	case int64:
		return big.NewInt(x), true
	case uint:
		return new(big.Int).SetUint64(uint64(x)), true
	case uint8:
		return big.NewInt(int64(x)), true
	case uint16:
		return big.NewInt(int64(x)), true
	case uint32:
		return big.NewInt(int64(x)), true
	case uint64:
		return new(big.Int).SetUint64(x), true
	}
	return nil, false
}
