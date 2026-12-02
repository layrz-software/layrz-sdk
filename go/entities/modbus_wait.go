package entities

import (
	"encoding/json"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// ModbusWait represents a Modbus command waiting to be sent to, or acknowledged by, a device.
// It mirrors Python's layrz_sdk.entities.modbus.ModbusWait.
type ModbusWait struct {
	// Status of the Modbus command.
	Status enums.ModbusStatus `json:"status"`
	// Structure is the Modbus schema of the command.
	Structure enums.ModbusSchema `json:"structure"`
	// PortId is the port identifier. Accepts a JSON integer or a decimal string.
	PortId int `json:"port_id"`
	// SplitEach is the number of items per split. Accepts a JSON integer or a decimal string;
	// any other value (null, float, non-numeric string) becomes 0.
	SplitEach int `json:"split_each"`
	// DataLength is the length of data to read. Accepts a JSON integer or a base-16 string.
	DataLength int `json:"data_length"`
	// DataAddress is the address to read from. Accepts a JSON integer or a base-16 string.
	DataAddress int `json:"data_address"`
	// FunctionCode is the Modbus function code. Accepts a JSON integer or a base-16 string.
	FunctionCode int `json:"function_code"`
	// ControllerAddress is the address of the Modbus controller. Accepts a JSON integer or a
	// base-16 string.
	ControllerAddress int `json:"controller_address"`
}

// UnmarshalJSON decodes a ModbusWait applying the Python coercions: port_id is an integer or a
// decimal string (anything else is an error), split_each is leniently coerced (invalid values
// become 0), and the remaining numeric fields are integers or base-16 strings.
func (w *ModbusWait) UnmarshalJSON(data []byte) error {
	var aux struct {
		Status            enums.ModbusStatus `json:"status"`
		Structure         enums.ModbusSchema `json:"structure"`
		PortId            json.RawMessage    `json:"port_id"`
		SplitEach         json.RawMessage    `json:"split_each"`
		DataLength        json.RawMessage    `json:"data_length"`
		DataAddress       json.RawMessage    `json:"data_address"`
		FunctionCode      json.RawMessage    `json:"function_code"`
		ControllerAddress json.RawMessage    `json:"controller_address"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("modbus wait: %w", err)
	}
	if !aux.Status.IsValid() {
		return fmt.Errorf("modbus wait: invalid status %q", aux.Status)
	}
	if !aux.Structure.IsValid() {
		return fmt.Errorf("modbus wait: invalid structure %q", aux.Structure)
	}

	parsed := ModbusWait{Status: aux.Status, Structure: aux.Structure}
	fields := []struct {
		name string
		raw  json.RawMessage
		base int
		dst  *int
	}{
		{"port_id", aux.PortId, 10, &parsed.PortId},
		{"data_length", aux.DataLength, 16, &parsed.DataLength},
		{"data_address", aux.DataAddress, 16, &parsed.DataAddress},
		{"function_code", aux.FunctionCode, 16, &parsed.FunctionCode},
		{"controller_address", aux.ControllerAddress, 16, &parsed.ControllerAddress},
	}
	for _, f := range fields {
		v, err := decodeFlexInt(f.raw, f.base)
		if err != nil {
			return fmt.Errorf("modbus wait: %s: %w", f.name, err)
		}
		*f.dst = v
	}

	// Python swallows every failure for split_each and falls back to 0.
	if v, err := decodeFlexInt(aux.SplitEach, 10); err == nil {
		parsed.SplitEach = v
	}

	*w = parsed
	return nil
}
