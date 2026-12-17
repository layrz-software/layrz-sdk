package entities

import (
	"encoding/json"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// DefaultPrimaryDevice is the primary_device Python writes when none is set.
const DefaultPrimaryDevice = "N/A"

// AssetConstants holds the per-asset constants computed alongside the telemetry.
type AssetConstants struct {
	// DistanceTraveled is the total distance traveled by the asset in meters.
	DistanceTraveled float64 `json:"distance_traveled"`
	// PrimaryDevice is the primary device associated with the asset. An empty value is written
	// as "N/A", the Python default.
	PrimaryDevice string `json:"primary_device"`
	// ElapsedTime is the total elapsed time for the asset, serialized as float seconds.
	ElapsedTime types.Duration `json:"elapsed_time"`
}

// MarshalJSON writes the distance with Python repr formatting and applies the "N/A" default.
func (c AssetConstants) MarshalJSON() ([]byte, error) {
	primary := c.PrimaryDevice
	if primary == "" {
		primary = DefaultPrimaryDevice
	}
	return json.Marshal(struct {
		DistanceTraveled types.PyFloat  `json:"distance_traveled"`
		PrimaryDevice    string         `json:"primary_device"`
		ElapsedTime      types.Duration `json:"elapsed_time"`
	}{types.PyFloat(c.DistanceTraveled), primary, c.ElapsedTime})
}

// UnmarshalJSON decodes the constants applying the Python defaults for absent keys: a primary
// device of "N/A", zero distance and zero elapsed time.
func (c *AssetConstants) UnmarshalJSON(data []byte) error {
	type alias AssetConstants
	aux := alias{PrimaryDevice: DefaultPrimaryDevice}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*c = AssetConstants(aux)
	return nil
}
