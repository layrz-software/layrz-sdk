package lcl

import (
	"errors"
	"fmt"
	"math"
	"math/big"
)

var (
	errIntTooLarge = errors.New("int too large to convert to float")
	errDivZero     = errors.New("division by zero")
)

// isNumber reports whether v is a Python bool, int or float.
func isNumber(v Value) bool {
	switch v.(type) {
	case bool, *big.Int, float64:
		return true
	}
	return false
}

// isIntLike reports whether v is a Python bool or int.
func isIntLike(v Value) bool {
	switch v.(type) {
	case bool, *big.Int:
		return true
	}
	return false
}

// toBig converts a bool or int to a *big.Int, or returns nil for any other value.
func toBig(v Value) *big.Int {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewInt(1)
		}
		return new(big.Int)
	case *big.Int:
		return x
	}
	return nil
}

// bigToFloat converts like Python's float(int), raising OverflowError when the value does not fit.
func bigToFloat(i *big.Int) (float64, error) {
	if i.IsInt64() {
		return float64(i.Int64()), nil
	}
	f, _ := new(big.Float).SetInt(i).Float64()
	if math.IsInf(f, 0) {
		return 0, errIntTooLarge
	}
	return f, nil
}

// numToFloat converts a bool, int or float to float64.
func numToFloat(v Value) (float64, error) {
	if f, ok := v.(float64); ok {
		return f, nil
	}
	return bigToFloat(toBig(v))
}

// floatToBig truncates a finite float64 toward zero.
func floatToBig(f float64) *big.Int {
	i, _ := new(big.Float).SetFloat64(f).Int(nil)
	return i
}

// checkFiniteForInt raises the errors int(), math.floor() and friends raise on NaN and infinity.
func checkFiniteForInt(f float64) error {
	if math.IsNaN(f) {
		return errors.New("cannot convert float NaN to integer")
	}
	if math.IsInf(f, 0) {
		return errors.New("cannot convert float infinity to integer")
	}
	return nil
}

// operands is a coerced pair of numeric operands.
type operands struct {
	ai, bi *big.Int
	af, bf float64
	ints   bool
}

// coerce prepares two numbers (bool, int, float) for an arithmetic operation. When both are integers the big.Int
// fields are set, otherwise both are converted to float64 and an OverflowError may be returned.
func coerce(a, b Value) (operands, error) {
	if isIntLike(a) && isIntLike(b) {
		return operands{ai: toBig(a), bi: toBig(b), ints: true}, nil
	}
	af, err := numToFloat(a)
	if err != nil {
		return operands{}, err
	}
	bf, err := numToFloat(b)
	if err != nil {
		return operands{}, err
	}
	return operands{af: af, bf: bf}, nil
}

// unsupportedOperand builds the TypeError for a binary operator.
func unsupportedOperand(op string, a, b Value) error {
	if op == opPow {
		op = "** or pow()"
	}
	return fmt.Errorf("unsupported operand type(s) for %s: '%s' and '%s'", op, typeName(a), typeName(b))
}

// cmpNumbers compares two numbers exactly like Python (int against float without rounding). The second result is
// true when the operands are unordered (a NaN is involved).
func cmpNumbers(a, b Value) (int, bool) {
	if isIntLike(a) && isIntLike(b) {
		return toBig(a).Cmp(toBig(b)), false
	}
	af, aIsFloat := a.(float64)
	bf, bIsFloat := b.(float64)
	if aIsFloat && bIsFloat {
		return cmpFloats(af, bf)
	}
	if aIsFloat {
		c, un := cmpFloatBig(af, toBig(b))
		return c, un
	}
	c, un := cmpFloatBig(bf, toBig(a))
	return -c, un
}

func cmpFloats(a, b float64) (int, bool) {
	switch {
	case math.IsNaN(a) || math.IsNaN(b):
		return 0, true
	case a < b:
		return -1, false
	case a > b:
		return 1, false
	}
	return 0, false
}

// cmpFloatBig compares a float with an int exactly.
func cmpFloatBig(f float64, i *big.Int) (int, bool) {
	switch {
	case math.IsNaN(f):
		return 0, true
	case math.IsInf(f, 1):
		return 1, false
	case math.IsInf(f, -1):
		return -1, false
	}
	return new(big.Float).SetFloat64(f).Cmp(new(big.Float).SetInt(i)), false
}

func nan() float64 { return math.NaN() }

func inf(sign int) float64 { return math.Inf(sign) }
