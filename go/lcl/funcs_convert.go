package lcl

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

const (
	msgInvalidHex = "Invalid hex string"
	msgInvalidInt = "Invalid int value"
)

// unaryArg validates the argument list of the one-argument conversion functions. When done is true the caller
// returns out (an LCL result) and err (a Python exception) as they are.
func unaryArg(args []Value) (a0 Value, out Value, done bool, err error) {
	if len(args) > 1 {
		return nil, arity(1, len(args)), true, nil
	}
	if a0, err = first(args); err != nil {
		return nil, nil, true, err
	}
	return a0, nil, a0 == nil, nil
}

func fnToBool(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	return truthy(a0), nil
}

func fnToStr(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	return pyStr(a0)
}

func fnToInt(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	return pyInt(a0)
}

func fnToFloat(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	f, ferr := pyFloat(a0)
	if ferr != nil {
		return fmt.Sprintf(msgNotReal, typeName(a0)), nil
	}
	return f, nil
}

func fnConcat(_ *engine, args []Value) (Value, error) {
	var b strings.Builder
	for _, v := range args {
		if v == nil {
			return nil, nil
		}
	}
	for _, v := range args {
		s, err := pyStr(v)
		if err != nil {
			return nil, err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

func fnHexToStr(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	hexa, ok := a0.(string)
	if !ok {
		return nil, fmt.Errorf("'%s' object has no attribute 'startswith'", typeName(a0))
	}
	hexa = strings.TrimPrefix(hexa, "0x")
	raw, ok := fromHex(hexa)
	if !ok {
		return msgInvalidHex, nil
	}
	for _, c := range raw {
		if c >= utf8.RuneSelf {
			return msgInvalidHex, nil
		}
	}
	return string(raw), nil
}

// fromHex mirrors bytes.fromhex: pairs of hex digits, with ASCII whitespace allowed between pairs.
func fromHex(s string) ([]byte, bool) {
	var out []byte
	for i := 0; i < len(s); {
		switch s[i] {
		case ' ', '\t', '\n', '\r', '\v', '\f':
			i++
			continue
		}
		if i+1 >= len(s) {
			return nil, false
		}
		hi, ok1 := hexLetterOrDigit(s[i])
		lo, ok2 := hexLetterOrDigit(s[i+1])
		if !ok1 || !ok2 {
			return nil, false
		}
		out = append(out, byte(hi<<4|lo))
		i += 2
	}
	return out, true
}

func hexLetterOrDigit(c byte) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	return hexLetter(rune(c))
}

func fnStrToHex(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	s, err := pyStr(a0)
	if err != nil {
		return nil, err
	}
	if err := asciiEncodeError(s); err != nil {
		return nil, err
	}
	var b strings.Builder
	for i := range len(s) {
		b.WriteByte(hexDigits[s[i]>>4])
		b.WriteByte(hexDigits[s[i]&0xf])
	}
	return b.String(), nil
}

// asciiEncodeError reproduces the UnicodeEncodeError of str.encode('ASCII'), or nil when s is pure ASCII.
func asciiEncodeError(s string) error {
	runes := []rune(s)
	start := -1
	for i, r := range runes {
		if r >= utf8.RuneSelf {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	end := start
	for end < len(runes) && runes[end] >= utf8.RuneSelf {
		end++
	}
	if end-start == 1 {
		return fmt.Errorf("'ascii' codec can't encode character '%s' in position %d: ordinal not in range(128)",
			escapeRune(runes[start]), start)
	}
	return fmt.Errorf("'ascii' codec can't encode characters in position %d-%d: ordinal not in range(128)",
		start, end-1)
}

func fnHexToInt(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	s, ok := a0.(string)
	if !ok {
		return msgInvalidHex, nil
	}
	i, ok := parseIntBase(s, 16)
	if !ok {
		return msgInvalidHex, nil
	}
	return i, nil
}

func fnIntToHex(_ *engine, args []Value) (Value, error) {
	a0, out, done, err := unaryArg(args)
	if done {
		return out, err
	}
	i, ierr := pyInt(a0)
	if ierr != nil {
		return msgInvalidInt, nil
	}
	// hex(n)[2:]: for negative numbers hex() yields "-0x..." so the slice keeps the "x".
	h := "0x" + new(big.Int).Abs(i).Text(16)
	if i.Sign() < 0 {
		h = "-" + h
	}
	return h[2:], nil
}

func fnSubstring(_ *engine, args []Value) (Value, error) {
	if len(args) < 2 {
		return arity(2, len(args)), nil
	}
	if len(args) > 3 {
		return arity(3, len(args)), nil
	}
	if args[0] == nil {
		return nil, nil
	}
	s, ok := args[0].(string)
	if !ok {
		return sprintf(msgDifferentTypes, tyStr, typeName(args[0])), nil
	}
	if args[1] == nil {
		return nil, nil
	}
	if !isIntLike(args[1]) {
		return sprintf(msgDifferentTypes, tyInt, typeName(args[1])), nil
	}
	runes := []rune(s)
	start := clampIndex(toBig(args[1]), len(runes))
	if len(args) < 3 {
		return string(runes[start:]), nil
	}
	if args[2] == nil {
		return nil, nil
	}
	if !isIntLike(args[2]) {
		return sprintf(msgDifferentTypes, tyStr, typeName(args[2])), nil
	}
	stop := clampIndex(toBig(args[2]), len(runes))
	if start >= stop {
		return "", nil
	}
	return string(runes[start:stop]), nil
}

// clampIndex normalizes a slice bound like Python: negative values count from the end, then clamp to [0, n].
func clampIndex(i *big.Int, n int) int {
	if i.Sign() < 0 {
		i = new(big.Int).Add(i, big.NewInt(int64(n)))
		if i.Sign() < 0 {
			return 0
		}
	}
	if !i.IsInt64() || i.Int64() > int64(n) {
		return n
	}
	return int(i.Int64())
}
