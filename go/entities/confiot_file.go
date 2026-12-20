package entities

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// ConfIoTFile is the file that contains the configuration of some Layrz modules (a .confiot file). It
// mirrors Dart's ConfIoTFile and Python's layrz_sdk.entities.ConfIoTFile.
//
// When decoding, a missing namespace is UNKNOWN and a missing rev is 1.
type ConfIoTFile struct {
	// Namespace is the section of the file; it decides how Configuration is interpreted.
	Namespace enums.ConfIoTNamespace `json:"namespace"`
	// Rev is the revision of the file.
	Rev int `json:"rev"`
	// Configuration is the raw configuration of the file; nil is written as null.
	Configuration []map[string]any `json:"configuration"`

	// rawConfiguration keeps the entries exactly as decoded, so numbers such as 5.0 keep their float form when
	// CommandsConfiguration parses them. It is empty for files built in code.
	rawConfiguration []json.RawMessage
}

// UnmarshalJSON decodes a ConfIoTFile applying the defaults namespace=UNKNOWN and rev=1.
func (f *ConfIoTFile) UnmarshalJSON(data []byte) error {
	type plain ConfIoTFile
	aux := plain{Namespace: enums.ConfIoTNamespaceUnknown, Rev: 1}
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decoding ConfIoTFile: %w", err)
	}

	var raw struct {
		Configuration []json.RawMessage `json:"configuration"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decoding ConfIoTFile: %w", err)
	}

	*f = ConfIoTFile(aux)
	f.rawConfiguration = raw.Configuration
	return nil
}

// CommandsConfiguration parses Configuration as a list of CommandDefinition. It returns nil unless Namespace
// is COMMANDS, and silently drops the entries that fail to decode, like the Dart SDK.
func (f ConfIoTFile) CommandsConfiguration() []CommandDefinition {
	if f.Namespace != enums.ConfIoTNamespaceCommands || f.Configuration == nil {
		return nil
	}

	entries := make([]json.RawMessage, len(f.Configuration))
	for i, entry := range f.Configuration {
		entries[i] = f.entryJSON(i, entry)
	}

	out := make([]CommandDefinition, 0, len(entries))
	for _, raw := range entries {
		var def CommandDefinition
		if err := json.Unmarshal(raw, &def); err != nil {
			continue
		}
		out = append(out, def)
	}
	return out
}

// entryJSON returns the JSON of Configuration[i]: the text it was decoded from when it was not modified since,
// otherwise a fresh encoding. It returns nil when the entry cannot be encoded.
func (f ConfIoTFile) entryJSON(i int, entry map[string]any) json.RawMessage {
	if i < len(f.rawConfiguration) {
		var decoded map[string]any
		if err := json.Unmarshal(f.rawConfiguration[i], &decoded); err == nil && reflect.DeepEqual(decoded, entry) {
			return f.rawConfiguration[i]
		}
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return nil
	}
	return raw
}
