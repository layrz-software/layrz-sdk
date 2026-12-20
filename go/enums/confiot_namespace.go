package enums

import (
	"encoding/json"
	"fmt"
)

// ConfIoTNamespace identifies which section of a ConfIoT file a configuration payload belongs to. Unknown
// values decode as ConfIoTNamespaceUnknown, matching the Dart and Python SDKs.
type ConfIoTNamespace string

const (
	// ConfIoTNamespaceCommands refers to the commands definition.
	ConfIoTNamespaceCommands ConfIoTNamespace = "COMMANDS"
	// ConfIoTNamespaceConfig refers to the configuration definition.
	ConfIoTNamespaceConfig ConfIoTNamespace = "CONFIG"
	// ConfIoTNamespaceDeviceConfig refers to the device configuration definition, which can only be handled by
	// the official ConfIoT app.
	ConfIoTNamespaceDeviceConfig ConfIoTNamespace = "DEVICE_CONFIG"
	// ConfIoTNamespaceUnknown is used when the file was edited wrong or the namespace is not defined. It is
	// also the fallback for unknown values.
	ConfIoTNamespaceUnknown ConfIoTNamespace = "UNKNOWN"
)

// ParseConfIoTNamespace returns the ConfIoTNamespace for s, or ConfIoTNamespaceUnknown when s is not a
// known value.
func ParseConfIoTNamespace(s string) ConfIoTNamespace {
	switch v := ConfIoTNamespace(s); v {
	case ConfIoTNamespaceCommands, ConfIoTNamespaceConfig, ConfIoTNamespaceDeviceConfig, ConfIoTNamespaceUnknown:
		return v
	default:
		return ConfIoTNamespaceUnknown
	}
}

// String returns the wire value, falling back to "UNKNOWN" for unknown values.
func (n ConfIoTNamespace) String() string {
	return string(ParseConfIoTNamespace(string(n)))
}

// MarshalJSON writes the wire value, falling back to "UNKNOWN" for unknown values.
func (n ConfIoTNamespace) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.String())
}

// UnmarshalJSON decodes a JSON string; unknown values become ConfIoTNamespaceUnknown.
func (n *ConfIoTNamespace) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("decoding ConfIoTNamespace: %w", err)
	}

	*n = ParseConfIoTNamespace(v)
	return nil
}
