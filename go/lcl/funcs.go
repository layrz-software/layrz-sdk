package lcl

import (
	"errors"
	"fmt"
)

// lclFunc is the signature of every LCL function. A returned error models a Python exception; an LCL-level
// failure such as a wrong argument count is a normal string result.
type lclFunc func(e *engine, args []Value) (Value, error)

// Messages shared by several functions, identical to core.py.
const (
	msgDifferentTypes = "Invalid data types - arg1: %s - arg2: %s"
	msgDifferentRange = "Invalid data range, value: %s - Minimum: %s - Maximum: %s"
	msgNotReal        = "Invalid arguments - must be real number, not %s"
	msgArgNotReal     = "Invalid argument %d - must be real number, not %s"
)

var errIndex = errors.New("tuple index out of range")

// lclFunctions maps every LCL function name to its implementation.
var lclFunctions = map[string]lclFunc{
	"GET_PARAM":                 fnGetParam,
	"GET_SENSOR":                fnGetSensor,
	"CONSTANT":                  fnConstant,
	"GET_CUSTOM_FIELD":          fnGetCustomField,
	"COMPARE":                   fnCompare,
	"OR_OPERATOR":               fnOr,
	"AND_OPERATOR":              fnAnd,
	"SUM":                       fnSum,
	"SUBSTRACT":                 fnSubstract,
	"MULTIPLY":                  fnMultiply,
	"DIVIDE":                    fnDivide,
	"TO_BOOL":                   fnToBool,
	"TO_STR":                    fnToStr,
	"TO_INT":                    fnToInt,
	"CEIL":                      fnCeil,
	"FLOOR":                     fnFloor,
	"ROUND":                     fnRound,
	"SQRT":                      fnSqrt,
	"CONCAT":                    fnConcat,
	"NOW":                       fnNow,
	"RANDOM":                    fnRandom,
	"RANDOM_INT":                fnRandomInt,
	"GREATER_THAN_OR_EQUALS_TO": fnGreaterThanOrEquals,
	"GREATER_THAN":              fnGreaterThan,
	"LESS_THAN_OR_EQUALS_TO":    fnLessThanOrEquals,
	"LESS_THAN":                 fnLessThan,
	"DIFFERENT":                 fnDifferent,
	"HEX_TO_STR":                fnHexToStr,
	"STR_TO_HEX":                fnStrToHex,
	"HEX_TO_INT":                fnHexToInt,
	"INT_TO_HEX":                fnIntToHex,
	"TO_FLOAT":                  fnToFloat,
	"GET_DISTANCE_TRAVELED":     fnGetDistanceTraveled,
	"GET_PREVIOUS_SENSOR":       fnGetPreviousSensor,
	"IS_PARAMETER_PRESENT":      fnIsParameterPresent,
	"IS_SENSOR_PRESENT":         fnIsSensorPresent,
	"INSIDE_RANGE":              fnInsideRange,
	"OUTSIDE_RANGE":             fnOutsideRange,
	"GET_TIME_DIFFERENCE":       fnGetTimeDifference,
	"IF":                        fnIf,
	"REGEX":                     fnRegex,
	"IS_NONE":                   fnIsNone,
	"NOT":                       fnNot,
	"CONTAINS":                  fnContains,
	"STARTS_WITH":               fnStartsWith,
	"ENDS_WITH":                 fnEndsWith,
	"PRIMARY_DEVICE":            fnPrimaryDevice,
	"SUBSTRING":                 fnSubstring,
	"UNIX_TO_STR":               fnUnixToStr,
	"VERSION":                   fnVersion,
}

// arity is the LCL string result for a wrong number of arguments.
func arity(expected, given int) string {
	return fmt.Sprintf("Invalid number of arguments - Expected %d - Given %d", expected, given)
}

// first returns args[0], raising IndexError like Python's tuple indexing when it is missing.
func first(args []Value) (Value, error) {
	if len(args) == 0 {
		return nil, errIndex
	}
	return args[0], nil
}

// anyNil reports whether any of the values is None.
func anyNil(vs ...Value) bool {
	for _, v := range vs {
		if v == nil {
			return true
		}
	}
	return false
}

// standardize converts every int/float/bool argument to float like LclCore._standarize_datatypes.
func standardize(args []Value) ([]Value, error) {
	out := make([]Value, len(args))
	for i, a := range args {
		if isNumber(a) {
			f, err := numToFloat(a)
			if err != nil {
				return nil, err
			}
			out[i] = f
			continue
		}
		out[i] = a
	}
	return out, nil
}

// sameType mirrors isinstance(a, type(b)) for already standardized values.
func sameType(a, b Value) bool {
	return typeName(a) == typeName(b)
}

// sprintf is fmt.Sprintf; it exists so function files that only need message formatting stay import-light.
func sprintf(format string, a ...any) string {
	return fmt.Sprintf(format, a...)
}
