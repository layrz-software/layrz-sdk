package types

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// IntOrFloat is a JSON number that remembers whether it was an integer or a float, like the
// Python annotation float | int: 40 is written back as 40 and 40.0 as 40.0.
type IntOrFloat struct {
	// Int holds the value when IsFloat is false.
	Int int64
	// Float holds the value when IsFloat is true.
	Float float64
	// IsFloat reports which of the two fields is meaningful.
	IsFloat bool
}

// NewInt returns an IntOrFloat holding an integer.
func NewInt(v int64) *IntOrFloat { return &IntOrFloat{Int: v} }

// NewFloat returns an IntOrFloat holding a float.
func NewFloat(v float64) *IntOrFloat { return &IntOrFloat{Float: v, IsFloat: true} }

// Float64 returns the value as a float64.
func (n IntOrFloat) Float64() float64 {
	if n.IsFloat {
		return n.Float
	}
	return float64(n.Int)
}

// MarshalJSON writes integers as plain integers and floats with Python repr formatting.
func (n IntOrFloat) MarshalJSON() ([]byte, error) {
	if n.IsFloat {
		return PyFloat(n.Float).MarshalJSON()
	}
	return json.Marshal(n.Int)
}

// UnmarshalJSON accepts any JSON number; literals without fraction or exponent become integers.
func (n *IntOrFloat) UnmarshalJSON(data []byte) error {
	literal := string(bytes.TrimSpace(data))
	number := json.Number(literal)
	if !strings.ContainsAny(literal, ".eE") {
		if i, err := number.Int64(); err == nil {
			*n = IntOrFloat{Int: i}
			return nil
		}
	}
	f, err := number.Float64()
	if err != nil {
		return fmt.Errorf("invalid number %q: %w", literal, err)
	}
	*n = IntOrFloat{Float: f, IsFloat: true}
	return nil
}
