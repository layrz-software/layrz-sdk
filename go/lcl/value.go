package lcl

import "math/big"

// Python type names as reported by type(x).__name__.
const (
	tyNone   = "NoneType"
	tyBool   = "bool"
	tyInt    = "int"
	tyFloat  = "float"
	tyStr    = "str"
	tyList   = "list"
	tyDict   = "dict"
	tyMethod = "method"
)

// Python literal spellings.
const (
	litNone  = "None"
	litTrue  = "True"
	litFalse = "False"
)

// Value is a Python value. The dynamic type is one of: nil (None), bool, *big.Int (int), float64, string (str),
// *List, *Dict or *funcValue. Values are treated as immutable once built.
type Value any

// List is a Python list.
type List struct {
	// Items holds the list elements in order.
	Items []Value
}

// Dict is a Python dict restricted to string keys, preserving insertion order.
type Dict struct {
	keys []string
	vals map[string]Value
}

// NewDict creates an empty Dict.
func NewDict() *Dict {
	return &Dict{vals: map[string]Value{}}
}

// Set stores a value. Re-assigning an existing key keeps its original position, like a Python dict.
func (d *Dict) Set(key string, v Value) {
	if _, ok := d.vals[key]; !ok {
		d.keys = append(d.keys, key)
	}
	d.vals[key] = v
}

// Get returns the value stored under key. It is safe to call on a nil Dict.
func (d *Dict) Get(key string) (Value, bool) {
	if d == nil {
		return nil, false
	}
	v, ok := d.vals[key]
	return v, ok
}

// Len returns the number of entries. It is safe to call on a nil Dict.
func (d *Dict) Len() int {
	if d == nil {
		return 0
	}
	return len(d.keys)
}

// Keys returns the keys in insertion order. The returned slice must not be modified.
func (d *Dict) Keys() []string {
	if d == nil {
		return nil
	}
	return d.keys
}

// funcValue is the value of a bare LCL function name (a bound method in Python).
type funcValue struct {
	name string
}

// typeName returns Python's type(v).__name__.
func typeName(v Value) string {
	switch v.(type) {
	case nil:
		return tyNone
	case bool:
		return tyBool
	case *big.Int:
		return tyInt
	case float64:
		return tyFloat
	case string:
		return tyStr
	case *List:
		return tyList
	case *Dict:
		return tyDict
	default:
		return tyMethod
	}
}

// truthy implements Python truth testing.
func truthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case *big.Int:
		return x.Sign() != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case *List:
		return len(x.Items) > 0
	case *Dict:
		return x.Len() > 0
	default:
		return true
	}
}

// newInt builds a Python int from an int64.
func newInt(i int64) *big.Int {
	return big.NewInt(i)
}
