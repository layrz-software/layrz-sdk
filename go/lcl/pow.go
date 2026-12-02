package lcl

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const powPrec = 320

// exactPow computes x**y correctly rounded when y is an integer or a half-integer of modest size, matching the
// (almost always exact) glibc pow that CPython calls. Go's math.Pow can be one ulp off. The second result is false
// when the case is not handled and the caller must fall back to math.Pow.
func exactPow(x, y float64) (float64, bool) {
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsInf(y, 0) || x == 0 || math.Abs(y) > 1024 {
		return 0, false
	}
	twice := y * 2
	if twice != math.Floor(twice) {
		return 0, false
	}
	k := int64(math.Abs(twice))
	if k%2 == 1 && x < 0 {
		return 0, false
	}
	base := new(big.Float).SetPrec(powPrec).SetFloat64(math.Abs(x))
	result := new(big.Float).SetPrec(powPrec).SetInt64(1)
	for n, sq := k/2, new(big.Float).SetPrec(powPrec).Set(base); n > 0; n >>= 1 {
		if n&1 == 1 {
			result.Mul(result, sq)
		}
		sq.Mul(sq, sq)
	}
	if k%2 == 1 {
		result.Mul(result, base.Sqrt(base))
	}
	if y < 0 {
		result.Quo(new(big.Float).SetPrec(powPrec).SetInt64(1), result)
	}
	if x < 0 && int64(math.Abs(y))%2 == 1 {
		result.Neg(result)
	}
	f, _ := result.Float64()
	return f, true
}

// formatPercent implements `str % value` for format strings without conversion specifiers; anything that needs
// real printf-style formatting is reported as unsupported.
func formatPercent(format string, arg Value) (Value, error) {
	var out strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			out.WriteByte(format[i])
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			out.WriteByte('%')
			i++
			continue
		}
		return nil, &unsupportedError{what: "printf-style string formatting"}
	}
	switch arg.(type) {
	case *List, *Dict:
		return out.String(), nil
	}
	return nil, errors.New("not all arguments converted during string formatting")
}
