package entities

import (
	"encoding/json"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// CommandDefinition describes a command that can be sent to a device. It mirrors Dart's CommandDefinition
// and Python's layrz_sdk.entities.CommandDefinition.
//
// Unknown keys (for example the legacy "translationKey" of old .confiot files) are ignored when decoding.
//
// Every key is always emitted when marshaling, with null for unset values. Name, Sources and Payload are
// required when decoding; nil Sources and Payload are written as empty arrays.
type CommandDefinition struct {
	// Name is the name of the command, which is also its translation key.
	Name string `json:"name"`
	// Description is the fallback name of the command when the translation is not available.
	Description *string `json:"description"`
	// Sources lists where the command comes from.
	Sources []enums.CommandDefinitionSource `json:"sources"`
	// Payload is the list of parameters of the command.
	Payload []CommandPayloadDefinition `json:"payload"`
}

// MarshalJSON writes every key, encoding nil Sources and Payload as empty arrays.
func (c CommandDefinition) MarshalJSON() ([]byte, error) {
	type plain CommandDefinition
	out := plain(c)
	if out.Sources == nil {
		out.Sources = []enums.CommandDefinitionSource{}
	}
	if out.Payload == nil {
		out.Payload = []CommandPayloadDefinition{}
	}

	data, err := json.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encoding CommandDefinition: %w", err)
	}
	return data, nil
}

// UnmarshalJSON decodes a CommandDefinition; a missing or null name, sources or payload is an error, like in
// the Dart SDK.
func (c *CommandDefinition) UnmarshalJSON(data []byte) error {
	type plain CommandDefinition
	aux := struct {
		Name    *string                          `json:"name"`
		Sources *[]enums.CommandDefinitionSource `json:"sources"`
		Payload *[]CommandPayloadDefinition      `json:"payload"`
		*plain
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decoding CommandDefinition: %w", err)
	}
	if aux.Name == nil {
		return fmt.Errorf("decoding CommandDefinition: %w: name", errMissingField)
	}
	if aux.Sources == nil {
		return fmt.Errorf("decoding CommandDefinition: %w: sources", errMissingField)
	}
	if aux.Payload == nil {
		return fmt.Errorf("decoding CommandDefinition: %w: payload", errMissingField)
	}

	c.Name = *aux.Name
	c.Sources = *aux.Sources
	c.Payload = *aux.Payload
	return nil
}
