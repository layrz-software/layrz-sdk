package entities

import (
	"encoding/json"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// StaticPosition represents a fixed position with latitude, longitude and optional altitude.
type StaticPosition struct {
	// Latitude of the static position. Should be in the range of -90 to 90.
	Latitude float64 `json:"latitude" validate:"required,min=-90,max=90"`
	// Longitude of the static position. Should be in the range of -180 to 180.
	Longitude float64 `json:"longitude" validate:"required,min=-180,max=180"`
	// Optional altitude of the static position. Measured in meters. Serialized as null when nil.
	Altitude *float64 `json:"altitude"`
}

// MarshalJSON writes latitude, longitude and altitude with Python repr formatting ("19.0",
// "1e-05"), like Python's json.dumps. A nil altitude is null. NaN and Inf are errors.
func (s StaticPosition) MarshalJSON() ([]byte, error) {
	out := struct {
		Latitude  types.PyFloat  `json:"latitude"`
		Longitude types.PyFloat  `json:"longitude"`
		Altitude  *types.PyFloat `json:"altitude"`
	}{Latitude: types.PyFloat(s.Latitude), Longitude: types.PyFloat(s.Longitude)}
	if s.Altitude != nil {
		alt := types.PyFloat(*s.Altitude)
		out.Altitude = &alt
	}
	return json.Marshal(out)
}
