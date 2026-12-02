package lcl

import (
	"fmt"
	"math"
)

// foldOp combines the running result with the next converted argument.
type foldOp func(acc Value, f float64) (Value, error)

// fold implements the shared loop of SUM, SUBSTRACT, MULTIPLY and DIVIDE. Arguments that cannot be converted with
// float(), and operations that raise, are skipped like the try/except blocks in core.py. seedFirst makes the first
// converted argument the initial value instead of being combined with 0; clearEarly reproduces MULTIPLY and
// DIVIDE, which clear their "first" flag before converting, so a failed first conversion does not retry.
func fold(args []Value, op foldOp, seedFirst, clearEarly bool) Value {
	var result Value = newInt(0)
	isFirst := seedFirst
	for _, num := range args {
		if num == nil {
			return nil
		}
		wasFirst := isFirst
		if clearEarly {
			isFirst = false
		}
		f, err := pyFloat(num)
		if err != nil {
			continue
		}
		if wasFirst {
			result, isFirst = f, false
			continue
		}
		if r, err := op(result, f); err == nil {
			result = r
		}
	}
	return result
}

func fnSum(_ *engine, args []Value) (Value, error) {
	return fold(args, func(acc Value, f float64) (Value, error) { return add(acc, f) }, false, false), nil
}

func fnSubstract(_ *engine, args []Value) (Value, error) {
	return fold(args, func(acc Value, f float64) (Value, error) { return subtract(acc, f) }, true, false), nil
}

func fnMultiply(_ *engine, args []Value) (Value, error) {
	return fold(args, func(acc Value, f float64) (Value, error) { return mul(acc, f) }, true, true), nil
}

func fnDivide(_ *engine, args []Value) (Value, error) {
	return fold(args, func(acc Value, f float64) (Value, error) { return trueDiv(acc, f) }, true, true), nil
}

// roundingFunc implements CEIL, FLOOR and ROUND with the given float rounding.
func roundingFunc(args []Value, round func(float64) float64) (Value, error) {
	if len(args) > 1 {
		return arity(1, len(args)), nil
	}
	a0, err := first(args)
	if err != nil {
		return nil, err
	}
	if a0 == nil {
		return nil, nil
	}
	if !isNumber(a0) {
		return fmt.Sprintf(msgNotReal, typeName(a0)), nil
	}
	if isIntLike(a0) {
		return toBig(a0), nil
	}
	f := round(a0.(float64))
	if err := checkFiniteForInt(f); err != nil {
		return nil, err
	}
	return floatToBig(f), nil
}

func fnCeil(_ *engine, args []Value) (Value, error) {
	return roundingFunc(args, math.Ceil)
}

func fnFloor(_ *engine, args []Value) (Value, error) {
	return roundingFunc(args, math.Floor)
}

func fnRound(_ *engine, args []Value) (Value, error) {
	return roundingFunc(args, math.RoundToEven)
}

func fnSqrt(_ *engine, args []Value) (Value, error) {
	if len(args) > 1 {
		return arity(1, len(args)), nil
	}
	a0, err := first(args)
	if err != nil {
		return nil, err
	}
	if a0 == nil {
		return nil, nil
	}
	if !isNumber(a0) {
		return nil, fmt.Errorf("must be real number, not %s", typeName(a0))
	}
	f, err := numToFloat(a0)
	if err != nil {
		return nil, err
	}
	if f < 0 {
		return nil, fmt.Errorf("expected a nonnegative input, got %s", floatRepr(f))
	}
	return math.Sqrt(f), nil
}
