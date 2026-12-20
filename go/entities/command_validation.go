package entities

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// macAddressPattern matches a MAC address as six colon separated hex pairs or as 12 hex digits.
var macAddressPattern = regexp.MustCompile(`^(?:[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){5}|[0-9A-Fa-f]{12})$`)

// CommandViolation is one rule broken by a payload.
type CommandViolation struct {
	// Path locates the offending value, for example "params[1].id". Top level parameters use their name.
	Path string
	// Message describes the broken rule. Messages are identical in the Go and Python SDKs.
	Message string
}

// String formats the violation as "<path>: <message>".
func (v CommandViolation) String() string { return v.Path + ": " + v.Message }

// CommandValidationError is returned by ValidatePayload and carries every violation found.
type CommandValidationError struct {
	// Violations lists all the broken rules, in definition order followed by unknown keys sorted by name.
	Violations []CommandViolation
}

// Error joins the violations as "<path>: <message>; <path>: <message>".
func (e *CommandValidationError) Error() string {
	parts := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		parts[i] = v.String()
	}
	return "invalid command payload: " + strings.Join(parts, "; ")
}

// ValidatePayload checks payload against the parameters of def and returns nil when it is valid, or a
// *CommandValidationError listing ALL the violations found.
//
// Rules, applied to every parameter (the same ones apply in the Python SDK, validate_payload):
//   - Keys that are not parameters of the definition are rejected ("unknown parameter").
//   - A parameter with IsRequired true must be present and not null. An absent or null optional parameter
//     is skipped.
//   - STRING: a string; MinLength/MaxLength count characters (runes); RegexPattern must match the whole string.
//   - INTEGER: a number without fractional part (3.0 is accepted, 3.5 is rejected); MinValue/MaxValue bound it.
//   - FLOAT: a number; MinValue/MaxValue bound it.
//   - BOOLEAN: a bool only.
//   - CHOICE: a string that is one of Choices.
//   - CHOICE_INDEX: an integer that is a valid index of Choices.
//   - NESTED: an object validated against Nested.
//   - LIST: an array of objects, each validated against Nested; at most MaxQuantity elements when set.
//   - BLUETOOTH_PAIR: a MAC address ("AA:BB:CC:DD:EE:FF" or 12 hex digits), or an array of MAC addresses with
//     at most MaxQuantity elements when set.
//
// Numbers may be any Go numeric type or json.Number (JSON decoding yields float64); strings are never coerced
// to numbers. RegexPattern uses the syntax common to Go RE2, Dart and Python: lookarounds and backreferences
// are not supported, and an invalid pattern is reported as a violation.
//
// Paths use the parameter name, "[i]" for array elements and "." for nested objects, for example
// "params[1].id".
func ValidatePayload(def CommandDefinition, payload map[string]any) error {
	violations := validateObject(def.Payload, payload, "")
	if len(violations) == 0 {
		return nil
	}
	return &CommandValidationError{Violations: violations}
}

// validateObject validates obj against params, prefixing every path with prefix.
func validateObject(params []CommandPayloadDefinition, obj map[string]any, prefix string) []CommandViolation {
	var out []CommandViolation
	known := make(map[string]struct{}, len(params))
	for i := range params {
		param := &params[i]
		known[param.Parameter] = struct{}{}
		path := joinParamPath(prefix, param.Parameter)

		value, present := obj[param.Parameter]
		if !present || value == nil {
			if param.IsRequired != nil && *param.IsRequired {
				out = append(out, CommandViolation{path, "is required"})
			}
			continue
		}
		out = append(out, validateValue(param, value, path)...)
	}

	unknown := make([]string, 0)
	for key := range obj {
		if _, ok := known[key]; !ok {
			unknown = append(unknown, key)
		}
	}
	sort.Strings(unknown)
	for _, key := range unknown {
		out = append(out, CommandViolation{joinParamPath(prefix, key), "unknown parameter"})
	}
	return out
}

// joinParamPath appends name to prefix with a dot separator.
func joinParamPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// validateValue validates a non-null value against one parameter definition.
func validateValue(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	switch param.DataType {
	case enums.CommandPayloadDataTypeInteger:
		return validateNumber(param, value, path, true)
	case enums.CommandPayloadDataTypeFloat:
		return validateNumber(param, value, path, false)
	case enums.CommandPayloadDataTypeBoolean:
		if _, ok := value.(bool); !ok {
			return violation(path, "must be a boolean")
		}
		return nil
	case enums.CommandPayloadDataTypeChoice:
		return validateChoice(param, value, path)
	case enums.CommandPayloadDataTypeChoiceIndex:
		return validateChoiceIndex(param, value, path)
	case enums.CommandPayloadDataTypeNested:
		obj, ok := value.(map[string]any)
		if !ok {
			return violation(path, "must be an object")
		}
		return validateObject(param.Nested, obj, path)
	case enums.CommandPayloadDataTypeList:
		return validateList(param, value, path)
	case enums.CommandPayloadDataTypeBluetoothPair:
		return validateBluetooth(param, value, path)
	default:
		return validateString(param, value, path)
	}
}

// violation builds a single-violation slice.
func violation(path, message string) []CommandViolation {
	return []CommandViolation{{path, message}}
}

// validateString applies the STRING rules.
func validateString(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	text, ok := value.(string)
	if !ok {
		return violation(path, "must be a string")
	}

	var out []CommandViolation
	length := utf8.RuneCountInString(text)
	if param.MinLength != nil && length < *param.MinLength {
		out = append(out, CommandViolation{path, fmt.Sprintf("must be at least %d characters", *param.MinLength)})
	}
	if param.MaxLength != nil && length > *param.MaxLength {
		out = append(out, CommandViolation{path, fmt.Sprintf("must be at most %d characters", *param.MaxLength)})
	}
	if param.RegexPattern != nil {
		re, err := regexp.Compile(`\A(?:` + *param.RegexPattern + `)\z`)
		switch {
		case err != nil:
			out = append(out, CommandViolation{path, "has an invalid regex pattern"})
		case !re.MatchString(text):
			out = append(out, CommandViolation{path, "does not match the pattern"})
		}
	}
	return out
}

// validateNumber applies the INTEGER (integral true) and FLOAT rules.
func validateNumber(param *CommandPayloadDefinition, value any, path string, integral bool) []CommandViolation {
	num, ok := toFloat(value)
	if !ok {
		if integral {
			return violation(path, "must be an integer")
		}
		return violation(path, "must be a number")
	}
	if integral && num != math.Trunc(num) {
		return violation(path, "must be an integer")
	}

	var out []CommandViolation
	if param.MinValue != nil && num < param.MinValue.Float64() {
		out = append(out, CommandViolation{path, "must be at least " + formatBound(param.MinValue.Float64())})
	}
	if param.MaxValue != nil && num > param.MaxValue.Float64() {
		out = append(out, CommandViolation{path, "must be at most " + formatBound(param.MaxValue.Float64())})
	}
	return out
}

// formatBound renders a bound like Python does: integral values without fraction, the rest as repr.
func formatBound(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return fmt.Sprintf("%d", int64(v))
	}
	return types.FormatPyFloat(v)
}

// validateChoice applies the CHOICE rules.
func validateChoice(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	text, ok := value.(string)
	if !ok {
		return violation(path, "must be a string")
	}
	for _, choice := range param.Choices {
		if choice == text {
			return nil
		}
	}
	return violation(path, "must be one of: "+strings.Join(param.Choices, ", "))
}

// validateChoiceIndex applies the CHOICE_INDEX rules.
func validateChoiceIndex(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	num, ok := toFloat(value)
	if !ok || num != math.Trunc(num) {
		return violation(path, "must be an integer")
	}
	if num < 0 || num >= float64(len(param.Choices)) {
		return violation(path, fmt.Sprintf("must be a valid choice index (0 to %d)", len(param.Choices)-1))
	}
	return nil
}

// validateList applies the LIST rules.
func validateList(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	items, ok := value.([]any)
	if !ok {
		return violation(path, "must be an array")
	}

	var out []CommandViolation
	if param.MaxQuantity != nil && len(items) > *param.MaxQuantity {
		out = append(out, CommandViolation{path, fmt.Sprintf("must contain at most %d items", *param.MaxQuantity)})
	}
	for i, item := range items {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		obj, isObj := item.(map[string]any)
		if !isObj {
			out = append(out, CommandViolation{itemPath, "must be an object"})
			continue
		}
		out = append(out, validateObject(param.Nested, obj, itemPath)...)
	}
	return out
}

// validateBluetooth applies the BLUETOOTH_PAIR rules.
func validateBluetooth(param *CommandPayloadDefinition, value any, path string) []CommandViolation {
	const message = "must be a MAC address (AA:BB:CC:DD:EE:FF or 12 hex digits)"
	switch typed := value.(type) {
	case string:
		if !macAddressPattern.MatchString(typed) {
			return violation(path, message)
		}
		return nil
	case []any:
		var out []CommandViolation
		if param.MaxQuantity != nil && len(typed) > *param.MaxQuantity {
			out = append(out, CommandViolation{path, fmt.Sprintf("must contain at most %d items", *param.MaxQuantity)})
		}
		for i, item := range typed {
			text, ok := item.(string)
			if !ok || !macAddressPattern.MatchString(text) {
				out = append(out, CommandViolation{fmt.Sprintf("%s[%d]", path, i), message})
			}
		}
		return out
	default:
		return violation(path, message)
	}
}

// toFloat converts any Go numeric value or json.Number to float64. Booleans, strings and non-finite numbers
// are not numbers.
func toFloat(value any) (float64, bool) {
	var num float64
	switch typed := value.(type) {
	case float64:
		num = typed
	case float32:
		num = float64(typed)
	case int:
		num = float64(typed)
	case int8:
		num = float64(typed)
	case int16:
		num = float64(typed)
	case int32:
		num = float64(typed)
	case int64:
		num = float64(typed)
	case uint:
		num = float64(typed)
	case uint8:
		num = float64(typed)
	case uint16:
		num = float64(typed)
	case uint32:
		num = float64(typed)
	case uint64:
		num = float64(typed)
	case json.Number:
		parsed, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		num = parsed
	default:
		return 0, false
	}
	if math.IsNaN(num) || math.IsInf(num, 0) {
		return 0, false
	}
	return num, true
}
