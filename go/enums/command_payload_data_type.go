package enums

import (
	"encoding/json"
	"fmt"
)

// CommandPayloadDataType is the data type of a command payload parameter. Unknown values decode as
// CommandPayloadDataTypeString, matching the Dart and Python SDKs.
type CommandPayloadDataType string

const (
	// CommandPayloadDataTypeString is any text. It is also the fallback for unknown values.
	CommandPayloadDataTypeString CommandPayloadDataType = "STRING"
	// CommandPayloadDataTypeInteger is a number without fractional part.
	CommandPayloadDataTypeInteger CommandPayloadDataType = "INTEGER"
	// CommandPayloadDataTypeFloat is any number.
	CommandPayloadDataTypeFloat CommandPayloadDataType = "FLOAT"
	// CommandPayloadDataTypeBoolean is a boolean value.
	CommandPayloadDataTypeBoolean CommandPayloadDataType = "BOOLEAN"
	// CommandPayloadDataTypeChoice is one value of a list of string choices.
	CommandPayloadDataTypeChoice CommandPayloadDataType = "CHOICE"
	// CommandPayloadDataTypeChoiceIndex is a list of choices, but the payload carries the index of the choice
	// instead of its value.
	CommandPayloadDataTypeChoiceIndex CommandPayloadDataType = "CHOICE_INDEX"
	// CommandPayloadDataTypeNested is a nested object described by the nested parameters.
	CommandPayloadDataTypeNested CommandPayloadDataType = "NESTED"
	// CommandPayloadDataTypeList is a list of objects, each one described by the nested parameters.
	CommandPayloadDataTypeList CommandPayloadDataType = "LIST"
	// CommandPayloadDataTypeBluetoothPair is a Bluetooth pairing: a MAC address, or a list of them.
	CommandPayloadDataTypeBluetoothPair CommandPayloadDataType = "BLUETOOTH_PAIR"
)

// ParseCommandPayloadDataType returns the CommandPayloadDataType for s, or CommandPayloadDataTypeString
// when s is not a known value.
func ParseCommandPayloadDataType(s string) CommandPayloadDataType {
	switch v := CommandPayloadDataType(s); v {
	case CommandPayloadDataTypeString, CommandPayloadDataTypeInteger, CommandPayloadDataTypeFloat,
		CommandPayloadDataTypeBoolean, CommandPayloadDataTypeChoice, CommandPayloadDataTypeChoiceIndex,
		CommandPayloadDataTypeNested, CommandPayloadDataTypeList, CommandPayloadDataTypeBluetoothPair:
		return v
	default:
		return CommandPayloadDataTypeString
	}
}

// String returns the wire value, falling back to "STRING" for unknown values.
func (t CommandPayloadDataType) String() string {
	return string(ParseCommandPayloadDataType(string(t)))
}

// MarshalJSON writes the wire value, falling back to "STRING" for unknown values.
func (t CommandPayloadDataType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

// UnmarshalJSON decodes a JSON string; unknown values become CommandPayloadDataTypeString.
func (t *CommandPayloadDataType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("decoding CommandPayloadDataType: %w", err)
	}

	*t = ParseCommandPayloadDataType(v)
	return nil
}
