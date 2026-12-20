package entities

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// errMissingField is wrapped by the decoders when a required JSON key is absent or null.
var errMissingField = errors.New("missing required field")

// CommandPayloadDefinition describes one parameter of a command payload. It mirrors Dart's
// CommandPayloadDefinition and Python's layrz_sdk.entities.CommandPayloadDefinition.
//
// Every key is always emitted when marshaling, with null for unset values, to match the .confiot files.
// Parameter and DataType are required when decoding.
//
// # List convention
//
// A parameter of type CommandPayloadDataTypeList carries an array of objects, and the shape of every element
// is given by Nested. CommandPayloadDataTypeNested carries a single object with the same shape.
//
// # Regular expressions
//
// RegexPattern must be a full-match pattern written in the syntax shared by Go RE2, Dart and Python:
// no lookarounds and no backreferences. See ValidatePayload.
type CommandPayloadDefinition struct {
	// Parameter is the name of the parameter, which is also its translation key.
	Parameter string `json:"parameter"`
	// Description is the fallback name of the parameter when the translation is not available.
	Description *string `json:"description"`
	// DataType is the data type of the parameter.
	DataType enums.CommandPayloadDataType `json:"dataType"`
	// IsRequired reports whether the parameter must be present.
	IsRequired *bool `json:"isRequired"`
	// MinValue is the minimum value. Only for INTEGER and FLOAT.
	MinValue *types.IntOrFloat `json:"minValue"`
	// MaxValue is the maximum value. Only for INTEGER and FLOAT.
	MaxValue *types.IntOrFloat `json:"maxValue"`
	// MinLength is the minimum length in characters. Only for STRING.
	MinLength *int `json:"minLength"`
	// MaxLength is the maximum length in characters. Only for STRING.
	MaxLength *int `json:"maxLength"`
	// Choices is the list of choices. For CHOICE and CHOICE_INDEX.
	Choices []string `json:"choices"`
	// RegexPattern is the full-match regular expression, as a string. Only for STRING.
	RegexPattern *string `json:"regexPattern"`
	// Nested describes the object (NESTED) or each element of the array (LIST).
	Nested []CommandPayloadDefinition `json:"nested"`
	// MaxQuantity is the maximum number of items. Only for LIST and BLUETOOTH_PAIR.
	MaxQuantity *int `json:"maxQuantity"`
}

// UnmarshalJSON decodes a CommandPayloadDefinition. Unknown data types become STRING; a missing or null
// parameter or dataType is an error, like in the Dart SDK.
func (p *CommandPayloadDefinition) UnmarshalJSON(data []byte) error {
	type plain CommandPayloadDefinition
	aux := struct {
		Parameter *string                       `json:"parameter"`
		DataType  *enums.CommandPayloadDataType `json:"dataType"`
		*plain
	}{plain: (*plain)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decoding CommandPayloadDefinition: %w", err)
	}
	if aux.Parameter == nil {
		return fmt.Errorf("decoding CommandPayloadDefinition: %w: parameter", errMissingField)
	}
	if aux.DataType == nil {
		return fmt.Errorf("decoding CommandPayloadDefinition: %w: dataType", errMissingField)
	}

	p.Parameter = *aux.Parameter
	p.DataType = *aux.DataType
	return nil
}
