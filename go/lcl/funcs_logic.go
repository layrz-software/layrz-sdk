package lcl

import "strings"

func fnCompare(_ *engine, args []Value) (Value, error) {
	return compareEquality(args, 2, false)
}

func fnDifferent(_ *engine, args []Value) (Value, error) {
	return compareEquality(args, 1, true)
}

// compareEquality implements COMPARE and DIFFERENT, which differ only in the advertised arity and the result.
func compareEquality(args []Value, advertised int, negate bool) (Value, error) {
	if len(args) != 2 {
		return arity(advertised, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	std, err := standardize(args)
	if err != nil {
		return nil, err
	}
	if !sameType(std[0], std[1]) {
		return sprintf(msgDifferentTypes, typeName(std[0]), typeName(std[1])), nil
	}
	return pyEq(std[0], std[1]) != negate, nil
}

func fnOr(_ *engine, args []Value) (Value, error) {
	result := false
	for _, v := range args {
		if v == nil {
			return nil, nil
		}
		if b, ok := v.(bool); ok {
			result = result || b
		}
	}
	return result, nil
}

func fnAnd(_ *engine, args []Value) (Value, error) {
	var result Value = false
	for i, v := range args {
		if v == nil {
			return nil, nil
		}
		if i == 0 {
			result = v
		} else if b, ok := v.(bool); ok {
			if truthy(result) {
				result = b
			}
		}
	}
	return result, nil
}

func fnGreaterThanOrEquals(_ *engine, args []Value) (Value, error) {
	return orderedFunc(args, cmpGe)
}

func fnGreaterThan(_ *engine, args []Value) (Value, error) {
	return orderedFunc(args, cmpGt)
}

func fnLessThanOrEquals(_ *engine, args []Value) (Value, error) {
	return orderedFunc(args, cmpLe)
}

func fnLessThan(_ *engine, args []Value) (Value, error) {
	return orderedFunc(args, cmpLt)
}

// requireReals returns the LCL error string for the first non-numeric argument, or "" when all are numbers.
func requireReals(std []Value) string {
	for i, v := range std {
		if _, ok := v.(float64); !ok {
			return sprintf(msgArgNotReal, i, typeName(v))
		}
	}
	return ""
}

// orderedFunc implements GREATER_THAN, LESS_THAN and their "or equals" variants.
func orderedFunc(args []Value, op string) (Value, error) {
	if len(args) != 2 {
		return arity(1, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	std, err := standardize(args)
	if err != nil {
		return nil, err
	}
	if msg := requireReals(std); msg != "" {
		return msg, nil
	}
	return pyOrder(op, std[0], std[1])
}

func fnInsideRange(_ *engine, args []Value) (Value, error) {
	if len(args) != 3 {
		return arity(3, len(args)), nil
	}
	if anyNil(args...) {
		return nil, nil
	}
	std, err := standardize(args)
	if err != nil {
		return nil, err
	}
	if msg := requireReals(std); msg != "" {
		return msg, nil
	}
	lower, err := pyOrder(cmpLe, std[1], std[0])
	if err != nil || !lower {
		return false, err
	}
	return pyOrder(cmpLe, std[0], std[2])
}

func fnOutsideRange(_ *engine, args []Value) (Value, error) {
	if len(args) != 3 {
		return arity(3, len(args)), nil
	}
	if anyNil(args...) {
		return nil, nil
	}
	std, err := standardize(args)
	if err != nil {
		return nil, err
	}
	if !sameType(std[0], std[1]) {
		return sprintf(msgDifferentRange, typeName(std[0]), typeName(std[1]), typeName(std[2])), nil
	}
	lower, err := pyOrder(cmpLe, std[1], std[0])
	if err != nil {
		return nil, err
	}
	if !lower {
		return true, nil
	}
	upper, err := pyOrder(cmpLe, std[0], std[2])
	return !upper, err
}

func fnNot(_ *engine, args []Value) (Value, error) {
	if len(args) != 1 {
		return arity(1, len(args)), nil
	}
	if args[0] == nil {
		return nil, nil
	}
	return !truthy(args[0]), nil
}

// stringPredicate implements CONTAINS, STARTS_WITH and ENDS_WITH: both arguments go through str() and pred
// receives them in call order (needle, haystack).
func stringPredicate(args []Value, pred func(needle, haystack string) bool) (Value, error) {
	if len(args) != 2 {
		return arity(2, len(args)), nil
	}
	if anyNil(args[0], args[1]) {
		return nil, nil
	}
	needle, err := pyStr(args[0])
	if err != nil {
		return nil, err
	}
	haystack, err := pyStr(args[1])
	if err != nil {
		return nil, err
	}
	return pred(needle, haystack), nil
}

func fnContains(_ *engine, args []Value) (Value, error) {
	return stringPredicate(args, func(a, b string) bool { return strings.Contains(b, a) })
}

func fnStartsWith(_ *engine, args []Value) (Value, error) {
	return stringPredicate(args, func(a, b string) bool { return strings.HasPrefix(b, a) })
}

func fnEndsWith(_ *engine, args []Value) (Value, error) {
	return stringPredicate(args, func(a, b string) bool { return strings.HasSuffix(b, a) })
}
