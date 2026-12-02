package entities

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/layrz-software/layrz-sdk/go/v4/helpers"
)

// DeviceMessage represents a message sent from or to a device.
type DeviceMessage struct {
	Id         *string        `json:"id"`
	DeviceId   int64          `json:"device_id"`
	Ident      string         `json:"ident"`
	ProtocolId int64          `json:"protocol_id"`
	Position   map[string]any `json:"position"`
	Payload    map[string]any `json:"payload"`
}

// MarshalJSON ensures nil maps serialize as {} rather than null, matching Python defaults, and
// writes the floats inside position and payload with Python repr formatting, like json.dumps
// (json.Number values are emitted verbatim).
func (d DeviceMessage) MarshalJSON() ([]byte, error) {
	type alias DeviceMessage
	a := alias(d)
	if a.Position == nil {
		a.Position = map[string]any{}
	}
	if a.Payload == nil {
		a.Payload = map[string]any{}
	}
	a.Position = pyMap(a.Position)
	a.Payload = pyMap(a.Payload)
	return json.Marshal(a)
}

// UnmarshalJSON validates that Id, if present, is a valid UUIDv7 string.
func (d *DeviceMessage) UnmarshalJSON(data []byte) error {
	type alias DeviceMessage
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	if a.Id != nil {
		parsed, err := uuid.Parse(*a.Id)
		if err != nil || parsed.Version() != 7 {
			return fmt.Errorf("id must be a valid UUIDv7, got %q", *a.Id)
		}
	}
	*d = DeviceMessage(a)
	return nil
}

// ReceivedAt extracts the timestamp embedded in the UUIDv7 Id.
// Returns current UTC time if Id is nil or not a valid UUIDv7. Divergence: Python raises when the
// id is not a UUID or not version 7; Go has no error return here and falls back to now.
func (a *DeviceMessage) ReceivedAt() time.Time {
	if a.Id == nil {
		return time.Now().UTC()
	}
	ts, err := helpers.ExtractTimestampFromUUIDv7(*a.Id)
	if err != nil {
		return time.Now().UTC()
	}
	return ts
}

// DatumGis returns the EPSG code for WGS 84
func (a *DeviceMessage) DatumGis() int32 {
	return 4326
}

// HasPoint checks if the device message contains valid latitude and longitude in its position.
// Accepts both float64 and integer numeric types.
func (a *DeviceMessage) HasPoint() bool {
	if a.Position == nil {
		return false
	}
	return toFloat64(a.Position["latitude"]) != nil && toFloat64(a.Position["longitude"]) != nil
}

// PointGis returns the GIS point representation of the device message as a WKT string, formatted
// like Python's f'POINT({longitude} {latitude})': integers print as plain decimals and floats use
// Python repr formatting.
func (a *DeviceMessage) PointGis() *string {
	if !a.HasPoint() {
		return nil
	}

	lat := a.Position["latitude"]
	lon := a.Position["longitude"]

	point := pointWKT(lon, lat)
	return &point
}

// DeviceMessageFromMap constructs a DeviceMessage from a raw telemetry map and a Device.
// Mirrors Python's DeviceMessage.parse_from_dict (layrz_sdk 4.2.11):
//   - the device must have a non-zero protocol ID;
//   - the "timestamp" key (Unix seconds) sets received_at; it must be a JSON number (float64,
//     any integer kind or json.Number), and values outside year 1..9999 or negative are
//     rejected. A missing key falls back to now. Divergence: Python also accepts true as 1.0;
//     Go rejects bool. Strings and null are rejected, as in Python;
//   - position.* keys populate position when numeric (ints stay int64, floats stay float64, and
//     json.Number is honoured so callers can decode with UseNumber); bool values are dropped
//     (divergence: Python coerces them to 1.0/0.0). The key is the part after "position.";
//   - every key not in RejectedKeys, position.* included, is copied untouched into payload.
func DeviceMessageFromMap(data *map[string]any, device *Device) (*DeviceMessage, error) {
	if data == nil {
		return nil, fmt.Errorf("data is nil")
	}

	if device == nil {
		return nil, fmt.Errorf("device is nil")
	}

	if device.ProtocolId == nil || *device.ProtocolId == 0 {
		return nil, fmt.Errorf("device protocol ID is required")
	}

	receivedAt := time.Now().UTC()
	if rawTimestamp, ok := (*data)["timestamp"]; ok {
		parsed, err := timeFromTimestamp(rawTimestamp)
		if err != nil {
			return nil, err
		}
		receivedAt = parsed
	}

	position := make(map[string]any)
	payload := make(map[string]any)

	for key, value := range *data {
		if posKey, ok := strings.CutPrefix(key, "position."); ok {
			if normalized, numeric := positionValue(value); numeric {
				position[posKey] = normalized
			}
		}

		if _, rejected := RejectedKeys[key]; !rejected {
			payload[key] = value
		}
	}

	idStr := helpers.ComposeUUIDv7String(receivedAt, helpers.BoundLower)

	return &DeviceMessage{
		Id:         &idStr,
		DeviceId:   device.Id,
		Ident:      device.Ident,
		ProtocolId: *device.ProtocolId,
		Position:   position,
		Payload:    payload,
	}, nil
}
