package entities

import (
	"encoding/json"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// SensorRange is an x/y range used to categorize sensor data.
type SensorRange struct {
	// X is the lower bound of the range.
	X float64 `json:"x"`
	// Y is the upper bound of the range.
	Y float64 `json:"y"`
}

// MarshalJSON writes both bounds with Python repr float formatting ("0.0", not "0").
func (r SensorRange) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		X types.PyFloat `json:"x"`
		Y types.PyFloat `json:"y"`
	}{types.PyFloat(r.X), types.PyFloat(r.Y)})
}
