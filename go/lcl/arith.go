package lcl

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

// Operator spellings shared by the parser, the evaluator and error messages.
const (
	opAdd      = "+"
	opSub      = "-"
	opMul      = "*"
	opDiv      = "/"
	opFloorDiv = "//"
	opMod      = "%"
	opPow      = "**"
	opAnd      = "&"
	opOr       = "|"
	opXor      = "^"
	opShl      = "<<"
	opShr      = ">>"
	opInvert   = "~"
)

// Resource guards: CPython would grind or run out of memory on these, the Go port reports an error instead.
const (
	maxResultBits  = 1 << 24
	maxRepeatBytes = 1 << 26
)

var (
	errTooLarge   = errors.New("result too large")
	errIndexSize  = errors.New("cannot fit 'int' into an index-sized integer")
	errNegShift   = errors.New("negative shift count")
	errZeroNegPow = errors.New("zero to a negative power")
	errComplex    = errors.New("Object of type complex is not JSON serializable") //nolint:staticcheck
	errOverflow   = errors.New("(34, 'Numerical result out of range')")
)

// binaryOp applies a binary arithmetic or bitwise operator with Python semantics.
func binaryOp(op string, a, b Value) (Value, error) {
	switch op {
	case opAdd:
		return add(a, b)
	case opMul:
		return mul(a, b)
	case opDiv:
		return trueDiv(a, b)
	case opFloorDiv, opMod:
		return floorDivMod(op, a, b)
	case opPow:
		return pow(a, b)
	case opAnd, opOr, opXor, opShl, opShr:
		return bitwise(op, a, b)
	}
	return subtract(a, b)
}

func add(a, b Value) (Value, error) {
	if isNumber(a) && isNumber(b) {
		o, err := coerce(a, b)
		if err != nil {
			return nil, err
		}
		if o.ints {
			return new(big.Int).Add(o.ai, o.bi), nil
		}
		return o.af + o.bf, nil
	}
	switch x := a.(type) {
	case string:
		if y, ok := b.(string); ok {
			return x + y, nil
		}
		return nil, fmt.Errorf("can only concatenate str (not \"%s\") to str", typeName(b))
	case *List:
		if y, ok := b.(*List); ok {
			items := make([]Value, 0, len(x.Items)+len(y.Items))
			items = append(items, x.Items...)
			return &List{Items: append(items, y.Items...)}, nil
		}
		return nil, fmt.Errorf("can only concatenate list (not \"%s\") to list", typeName(b))
	}
	return nil, unsupportedOperand(opAdd, a, b)
}

func subtract(a, b Value) (Value, error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand(opSub, a, b)
	}
	o, err := coerce(a, b)
	if err != nil {
		return nil, err
	}
	if o.ints {
		return new(big.Int).Sub(o.ai, o.bi), nil
	}
	return o.af - o.bf, nil
}

func mul(a, b Value) (Value, error) {
	if isNumber(a) && isNumber(b) {
		o, err := coerce(a, b)
		if err != nil {
			return nil, err
		}
		if o.ints {
			return new(big.Int).Mul(o.ai, o.bi), nil
		}
		return o.af * o.bf, nil
	}
	if isSequence(a) {
		return repeat(a, b, b)
	}
	if isSequence(b) {
		return repeat(b, a, a)
	}
	return nil, unsupportedOperand(opMul, a, b)
}

func isSequence(v Value) bool {
	switch v.(type) {
	case string, *List:
		return true
	}
	return false
}

// repeat implements sequence * int. other is the multiplier; bad is the operand named in the TypeError.
func repeat(seq, other, bad Value) (Value, error) {
	if !isIntLike(other) {
		return nil, fmt.Errorf("can't multiply sequence by non-int of type '%s'", typeName(bad))
	}
	n := toBig(other)
	if !n.IsInt64() {
		return nil, errIndexSize
	}
	if n.Sign() <= 0 {
		if _, ok := seq.(string); ok {
			return "", nil
		}
		return &List{}, nil
	}
	switch s := seq.(type) {
	case string:
		if !n.IsInt64() || (len(s) > 0 && n.Int64() > int64(maxRepeatBytes/len(s))) {
			return nil, errTooLarge
		}
		return strings.Repeat(s, int(n.Int64())), nil
	case *List:
		if !n.IsInt64() || (len(s.Items) > 0 && n.Int64() > int64(maxRepeatBytes/16/len(s.Items))) {
			return nil, errTooLarge
		}
		items := make([]Value, 0, len(s.Items)*int(n.Int64()))
		for range n.Int64() {
			items = append(items, s.Items...)
		}
		return &List{Items: items}, nil
	}
	return nil, errTooLarge
}

func trueDiv(a, b Value) (Value, error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand(opDiv, a, b)
	}
	o, err := coerce(a, b)
	if err != nil {
		return nil, err
	}
	if o.ints {
		if o.bi.Sign() == 0 {
			return nil, errDivZero
		}
		f, _ := new(big.Rat).SetFrac(o.ai, o.bi).Float64()
		if math.IsInf(f, 0) {
			return nil, errors.New("integer division result too large for a float")
		}
		if f == 0 && (o.ai.Sign() < 0) != (o.bi.Sign() < 0) {
			f = math.Copysign(0, -1)
		}
		return f, nil
	}
	if o.bf == 0 {
		return nil, errDivZero
	}
	return o.af / o.bf, nil
}

// floorDivMod implements // and % for numbers.
func floorDivMod(op string, a, b Value) (Value, error) {
	if s, ok := a.(string); ok && op == opMod {
		return formatPercent(s, b)
	}
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand(op, a, b)
	}
	o, err := coerce(a, b)
	if err != nil {
		return nil, err
	}
	if o.ints {
		if o.bi.Sign() == 0 {
			return nil, errDivZero
		}
		q, r := new(big.Int).QuoRem(o.ai, o.bi, new(big.Int))
		if r.Sign() != 0 && (r.Sign() < 0) != (o.bi.Sign() < 0) {
			q.Sub(q, big.NewInt(1))
			r.Add(r, o.bi)
		}
		if op == opMod {
			return r, nil
		}
		return q, nil
	}
	if o.bf == 0 {
		return nil, errDivZero
	}
	div, mod := floatDivmod(o.af, o.bf)
	if op == opMod {
		return mod, nil
	}
	return div, nil
}

// floatDivmod mirrors CPython's float_divmod.
func floatDivmod(vx, wx float64) (float64, float64) {
	mod := math.Mod(vx, wx)
	div := (vx - mod) / wx
	if mod != 0 {
		if (wx < 0) != (mod < 0) {
			mod += wx
			div--
		}
	} else {
		mod = math.Copysign(0, wx)
	}
	var floordiv float64
	if div != 0 {
		floordiv = math.Floor(div)
		if div-floordiv > 0.5 {
			floordiv++
		}
	} else {
		floordiv = math.Copysign(0, vx/wx)
	}
	return floordiv, mod
}

func pow(a, b Value) (Value, error) {
	if !isNumber(a) || !isNumber(b) {
		return nil, unsupportedOperand(opPow, a, b)
	}
	if isIntLike(a) && isIntLike(b) && toBig(b).Sign() >= 0 {
		return intPow(toBig(a), toBig(b))
	}
	af, err := numToFloat(a)
	if err != nil {
		return nil, err
	}
	bf, err := numToFloat(b)
	if err != nil {
		return nil, err
	}
	return floatPow(af, bf)
}

func intPow(base, exp *big.Int) (Value, error) {
	if base.IsInt64() {
		switch base.Int64() {
		case 0, 1:
			if exp.Sign() == 0 {
				return big.NewInt(1), nil
			}
			return new(big.Int).Set(base), nil
		case -1:
			if exp.Bit(0) == 0 {
				return big.NewInt(1), nil
			}
			return big.NewInt(-1), nil
		}
	}
	if !exp.IsInt64() || exp.Int64()*int64(base.BitLen()) > maxResultBits {
		return nil, errTooLarge
	}
	return new(big.Int).Exp(base, exp, nil), nil
}

// floatPow mirrors CPython's float_pow, including its error cases.
func floatPow(x, y float64) (Value, error) {
	if y == 0 {
		return 1.0, nil
	}
	if x == 0 && y < 0 {
		return nil, errZeroNegPow
	}
	if x < 0 && !math.IsInf(y, 0) && !math.IsNaN(y) && y != math.Floor(y) && !math.IsInf(x, 0) {
		return nil, errComplex
	}
	r, exact := exactPow(x, y)
	if !exact {
		r = math.Pow(x, y)
	}
	if math.IsInf(r, 0) && !math.IsInf(x, 0) && !math.IsInf(y, 0) {
		return nil, errOverflow
	}
	return r, nil
}

// bitwise implements & | ^ << >> for ints and bools.
func bitwise(op string, a, b Value) (Value, error) {
	if !isIntLike(a) || !isIntLike(b) {
		return nil, unsupportedOperand(op, a, b)
	}
	x, y := toBig(a), toBig(b)
	switch op {
	case opAnd, opOr, opXor:
		var r *big.Int
		switch op {
		case opAnd:
			r = new(big.Int).And(x, y)
		case opOr:
			r = new(big.Int).Or(x, y)
		default:
			r = new(big.Int).Xor(x, y)
		}
		_, aBool := a.(bool)
		_, bBool := b.(bool)
		if aBool && bBool {
			return r.Sign() != 0, nil
		}
		return r, nil
	}
	if y.Sign() < 0 {
		return nil, errNegShift
	}
	if !y.IsUint64() || y.Uint64() > maxResultBits {
		if op == opShr {
			if x.Sign() < 0 {
				return big.NewInt(-1), nil
			}
			return new(big.Int), nil
		}
		return nil, errTooLarge
	}
	if op == opShl {
		return new(big.Int).Lsh(x, uint(y.Uint64())), nil
	}
	return new(big.Int).Rsh(x, uint(y.Uint64())), nil
}

// unaryOp applies unary -, + or ~.
func unaryOp(op string, v Value) (Value, error) {
	switch op {
	case opInvert:
		if !isIntLike(v) {
			return nil, fmt.Errorf("bad operand type for unary ~: '%s'", typeName(v))
		}
		return new(big.Int).Not(toBig(v)), nil
	case opSub:
		switch x := v.(type) {
		case float64:
			return -x, nil
		case bool, *big.Int:
			return new(big.Int).Neg(toBig(x)), nil
		}
	default:
		switch x := v.(type) {
		case float64:
			return x, nil
		case bool, *big.Int:
			return toBig(x), nil
		}
	}
	return nil, fmt.Errorf("bad operand type for unary %s: '%s'", op, typeName(v))
}
