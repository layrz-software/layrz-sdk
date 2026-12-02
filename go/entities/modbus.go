package entities

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// ModbusConfig represents the configuration for Modbus communication.
type ModbusConfig struct {
	// PortId is the identifier of the Modbus port. It is required and must be a JSON string.
	PortId string `json:"port_id"`
	// IsEnabled indicates whether Modbus communication is enabled. Defaults to false.
	IsEnabled bool `json:"is_enabled"`
	// Parameters is a list of Modbus parameters for the device. Serialized as [] when nil.
	Parameters []ModbusParameter `json:"parameters"`
}

// MarshalJSON serializes a nil Parameters slice as [] to match the Python defaults.
func (c ModbusConfig) MarshalJSON() ([]byte, error) {
	type alias ModbusConfig
	a := alias(c)
	if a.Parameters == nil {
		a.Parameters = []ModbusParameter{}
	}
	return json.Marshal(a)
}

// UnmarshalJSON decodes a ModbusConfig. Like Python, port_id is required and must be a string
// (an integer, null or a missing key is an error), is_enabled defaults to false and parameters
// defaults to an empty list.
func (c *ModbusConfig) UnmarshalJSON(data []byte) error {
	var aux struct {
		PortId     *string           `json:"port_id"`
		IsEnabled  bool              `json:"is_enabled"`
		Parameters []ModbusParameter `json:"parameters"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("modbus config: %w", err)
	}
	if aux.PortId == nil {
		return errors.New("modbus config: port_id is required and must be a string")
	}
	*c = ModbusConfig{PortId: *aux.PortId, IsEnabled: aux.IsEnabled, Parameters: aux.Parameters}
	return nil
}

// ModbusParameter represents a single Modbus parameter configuration.
type ModbusParameter struct {
	// Schema used for the Modbus parameter.
	Schema enums.ModbusSchema `json:"schema"`
	// SplitEach indicates how many items to read per split. It will only used on MULTIPLE schema.
	// Accepts a JSON integer or a decimal string.
	SplitEach int `json:"split_each"`
	// Length of data to read. Accepts a JSON integer or a base-16 string.
	Length int `json:"data_length"`
	// Address to read the data from. Accepts a JSON integer or a base-16 string.
	Address int `json:"data_address"`
	// FunctionCode represents the Modbus function code to be used for this parameter.
	// Accepts a JSON integer or a base-16 string.
	FunctionCode int `json:"function_code"`
	// ControllerAddress represents the address of the Modbus controller.
	// Accepts a JSON integer or a base-16 string.
	ControllerAddress int `json:"controller_address"`
}

// ModubsParameter is the former, misspelled name of ModbusParameter.
//
// Deprecated: use ModbusParameter.
type ModubsParameter = ModbusParameter

// UnmarshalJSON decodes a ModbusParameter, mirroring the Python validators: split_each is a
// decimal integer or string (floats are rejected) and the remaining numeric fields are integers
// or base-16 strings (an optional 0x prefix is allowed).
func (p *ModbusParameter) UnmarshalJSON(data []byte) error {
	var aux struct {
		Schema            enums.ModbusSchema `json:"schema"`
		SplitEach         json.RawMessage    `json:"split_each"`
		Length            json.RawMessage    `json:"data_length"`
		Address           json.RawMessage    `json:"data_address"`
		FunctionCode      json.RawMessage    `json:"function_code"`
		ControllerAddress json.RawMessage    `json:"controller_address"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("modbus parameter: %w", err)
	}
	if !aux.Schema.IsValid() {
		return fmt.Errorf("modbus parameter: invalid schema %q", aux.Schema)
	}

	parsed := ModbusParameter{Schema: aux.Schema}
	fields := []struct {
		name string
		raw  json.RawMessage
		base int
		dst  *int
	}{
		{"split_each", aux.SplitEach, 10, &parsed.SplitEach},
		{"data_length", aux.Length, 16, &parsed.Length},
		{"data_address", aux.Address, 16, &parsed.Address},
		{"function_code", aux.FunctionCode, 16, &parsed.FunctionCode},
		{"controller_address", aux.ControllerAddress, 16, &parsed.ControllerAddress},
	}
	for _, f := range fields {
		v, err := decodeFlexInt(f.raw, f.base)
		if err != nil {
			return fmt.Errorf("modbus parameter: %s: %w", f.name, err)
		}
		*f.dst = v
	}
	*p = parsed
	return nil
}
