package enums

import (
	"encoding/json"
	"fmt"
)

// CommandDefinitionSource identifies where a command definition comes from. Unknown values decode as
// CommandDefinitionSourceCustom, matching the Dart and Python SDKs.
type CommandDefinitionSource string

const (
	// CommandDefinitionSourceFlespi refers to a command definition based on the Flespi API.
	CommandDefinitionSourceFlespi CommandDefinitionSource = "FLESPI"
	// CommandDefinitionSourceCustom refers to a custom command definition; it depends on the protocol and the
	// server. It is also the fallback for unknown values.
	CommandDefinitionSourceCustom CommandDefinitionSource = "CUSTOM"
	// CommandDefinitionSourceLayrzLink refers to a command definition based on the Layrz Link Protocol v2.
	CommandDefinitionSourceLayrzLink CommandDefinitionSource = "LAYRZ_LINK"
	// CommandDefinitionSourceBLE refers to a command definition based on the Bluetooth Low Energy protocol.
	CommandDefinitionSourceBLE CommandDefinitionSource = "BLE"
	// CommandDefinitionSourceSerial refers to a command definition based on the Serial protocol.
	CommandDefinitionSourceSerial CommandDefinitionSource = "SERIAL"
	// CommandDefinitionSourcePSG refers to a command definition based on the PSG API.
	CommandDefinitionSourcePSG CommandDefinitionSource = "PSG"
	// CommandDefinitionSourceNative refers to a command in the device's native protocol, for example the
	// Teltonika text commands.
	CommandDefinitionSourceNative CommandDefinitionSource = "NATIVE"
)

// ParseCommandDefinitionSource returns the CommandDefinitionSource for s, or
// CommandDefinitionSourceCustom when s is not a known value.
func ParseCommandDefinitionSource(s string) CommandDefinitionSource {
	switch v := CommandDefinitionSource(s); v {
	case CommandDefinitionSourceFlespi, CommandDefinitionSourceCustom, CommandDefinitionSourceLayrzLink,
		CommandDefinitionSourceBLE, CommandDefinitionSourceSerial, CommandDefinitionSourcePSG,
		CommandDefinitionSourceNative:
		return v
	default:
		return CommandDefinitionSourceCustom
	}
}

// String returns the wire value, falling back to "CUSTOM" for unknown values.
func (s CommandDefinitionSource) String() string {
	return string(ParseCommandDefinitionSource(string(s)))
}

// MarshalJSON writes the wire value, falling back to "CUSTOM" for unknown values.
func (s CommandDefinitionSource) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON decodes a JSON string; unknown values become CommandDefinitionSourceCustom.
func (s *CommandDefinitionSource) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("decoding CommandDefinitionSource: %w", err)
	}

	*s = ParseCommandDefinitionSource(v)
	return nil
}
