package entities

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// MarshalJSON serializes every field, turning nil slices into [] (nil pointers already become
// null), which is what the Python SDK dump produces.
func (a Asset) MarshalJSON() ([]byte, error) {
	type alias Asset
	out := alias(a)
	if out.Sensors == nil {
		out.Sensors = []Sensor{}
	}
	if out.CustomFields == nil {
		out.CustomFields = []CustomField{}
	}
	if out.Devices == nil {
		out.Devices = []Device{}
	}
	if out.Children == nil {
		out.Children = []Asset{}
	}
	if out.Points == nil {
		out.Points = []StaticPosition{}
	}
	if out.Contacts == nil {
		out.Contacts = []AssetContact{}
	}
	if out.AuthenticatedUsers == nil {
		out.AuthenticatedUsers = []User{}
	}
	if out.AuthenticatedAssets == nil {
		out.AuthenticatedAssets = []AuthenticatedAsset{}
	}
	return json.Marshal(out)
}

// UnmarshalJSON decodes an Asset with the same leniency as the Python SDK:
//   - static_position that is not a valid JSON object (a string, a list, an object with
//     non-numeric coordinates, null) becomes nil instead of an error;
//   - an operation_mode that is null or unknown is an error, while a missing or empty
//     operation_mode is left empty (Python requires it; Go keeps accepting it so nested payloads
//     that omit it, and zero-valued assets, still round-trip);
//   - ASSETMULTIPLE assets drop their devices, every other mode drops its children.
//
// Divergence: "points": null is accepted and yields a nil slice (Python rejects it).
func (a *Asset) UnmarshalJSON(data []byte) error {
	type alias Asset
	aux := struct {
		*alias
		StaticPosition json.RawMessage `json:"static_position"`
	}{alias: (*alias)(a)}
	*a = Asset{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	a.StaticPosition = lenientStaticPosition(aux.StaticPosition)

	var modeProbe struct {
		OperationMode json.RawMessage `json:"operation_mode"`
	}
	if err := json.Unmarshal(data, &modeProbe); err != nil {
		return err
	}
	present := len(modeProbe.OperationMode) > 0
	if (present && a.OperationMode != "") || bytes.Equal(bytes.TrimSpace(modeProbe.OperationMode), []byte("null")) {
		if !a.OperationMode.IsValid() {
			return fmt.Errorf("invalid asset operation_mode %s", bytes.TrimSpace(modeProbe.OperationMode))
		}
		if a.OperationMode == enums.AssetOperationModeAssetMultiple {
			a.Devices = nil
		} else {
			a.Children = nil
		}
	}
	return nil
}

// lenientStaticPosition decodes a static position, returning nil for anything that is not a
// JSON object with numeric latitude and longitude.
func lenientStaticPosition(raw json.RawMessage) *StaticPosition {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return nil
	}
	var fields struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		Altitude  *float64 `json:"altitude"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil || fields.Latitude == nil || fields.Longitude == nil {
		return nil
	}
	return &StaticPosition{Latitude: *fields.Latitude, Longitude: *fields.Longitude, Altitude: fields.Altitude}
}
