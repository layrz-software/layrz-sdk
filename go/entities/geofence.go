package entities

import (
	"bytes"
	"encoding/json"
)

// Geofence represents a geofence with its ID and name.
//
// The JSON output carries every field of the Python model: nil geometries are written as {} and a
// missing owner as null. Geometries are decoded with json.Number so integer and float
// coordinates keep the exact text they had in the input.
type Geofence struct {
	// ID is the unique identifier for the geofence.
	ID int64 `json:"id"`
	// Name is the name of the geofence.
	Name string `json:"name"`
	// Color is the color associated with the geofence. This color is in HEX format without alpha channel, e.g., "#FF5733".
	Color string `json:"color"`
	// GeomWGS84 is the geometry of the geofence in WGS84 format.
	GeomWGS84 map[string]any `json:"geom_wgs84"`
	// GeomWebMercator is the geometry of the geofence in Web Mercator format.
	GeomWebMercator map[string]any `json:"geom_web_mercator"`
	// OwnerId is the identifier of the user who owns the geofence. Serialized as null when nil.
	OwnerId *int64 `json:"owner_id"`
}

// MarshalJSON writes every field, turning nil geometries into {} and floats into Python repr text.
func (g Geofence) MarshalJSON() ([]byte, error) {
	type alias Geofence
	out := alias(g)
	out.GeomWGS84 = pyMap(out.GeomWGS84)
	out.GeomWebMercator = pyMap(out.GeomWebMercator)
	return json.Marshal(out)
}

// UnmarshalJSON decodes a Geofence preserving the number literals of the geometries.
func (g *Geofence) UnmarshalJSON(data []byte) error {
	type alias Geofence
	var aux alias
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&aux); err != nil {
		return err
	}
	*g = Geofence(aux)
	return nil
}
