package entities

import (
	"encoding/json"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// DefaultSensorMaxHistorySearch is the max_history_search Python applies when the field is
// absent.
const DefaultSensorMaxHistorySearch = types.IsoDuration(time.Minute)

// Sensor represents a sensor associated with a device.
//
// The JSON output carries every field Python's Sensor dumps. Note that max_history_search is
// written as an ISO 8601 duration string ("PT1M"), because the Python model has no serializer
// that turns it into seconds.
type Sensor struct {
	// Unique identifier of the sensor.
	Id int64 `json:"id"`
	// Name of the sensor.
	Name string `json:"name"`
	// Slug is the unique, URL friendly name of the sensor.
	Slug string `json:"slug"`
	// Type is the kind of the sensor. An empty value is written as UNKNOWN.
	Type enums.SensorType `json:"type"`
	// Subtype is the subtype of the sensor. An empty value is written as UNKNOWN.
	Subtype enums.SensorSubtype `json:"subtype"`
	// Formula used to compute the sensor value. A nil value is written as "".
	Formula *string `json:"formula"`
	// Script used to compute the sensor value. A nil value is written as "".
	Script *string `json:"script"`
	// Optional mask applied to the sensor data. A nil slice is written as [].
	Mask []SensorMask `json:"mask"`
	// Optional measuring unit of the sensor data.
	MeasuringUnit *string `json:"measuring_unit"`
	// HasValidator indicates whether the sensor validates its value against MinValue and MaxValue.
	HasValidator bool `json:"has_validator"`
	// MinValue is the minimum accepted value, used for validation.
	MinValue *types.IntOrFloat `json:"min_value"`
	// MaxValue is the maximum accepted value, used for validation.
	MaxValue *types.IntOrFloat `json:"max_value"`
	// IsInstant indicates whether the sensor provides real-time data.
	IsInstant bool `json:"is_instant"`
	// Ranges categorize the sensor data. A nil slice is written as [].
	Ranges []SensorRange `json:"ranges"`
	// HasHeaders indicates whether the sensor value carries headers.
	HasHeaders bool `json:"has_headers"`
	// Headers of the sensor value. A nil slice is written as [].
	Headers []string `json:"headers"`
	// CsvSeparator is the separator of CSV sensors. An empty value is written as ",".
	CsvSeparator string `json:"csv_separator"`
	// Parameter is the device parameter the sensor maps from.
	Parameter string `json:"parameter"`
	// ParentId is the identifier of the parent sensor, if any.
	ParentId *int64 `json:"parent_id"`
	// FunctionId is the identifier of the function used to compute the sensor, if any.
	FunctionId *int64 `json:"function_id"`
	// IsLegacy indicates whether the sensor is an older version.
	IsLegacy bool `json:"is_legacy"`
	// MaxHistorySearch is how far back the sensor may search the history. A nil value is written
	// as the default of one minute.
	MaxHistorySearch *types.IsoDuration `json:"max_history_search"`
}

// MarshalJSON writes every field, applying the Python defaults to unset values.
func (s Sensor) MarshalJSON() ([]byte, error) {
	type alias Sensor
	out := alias(s)
	if out.Type == "" {
		out.Type = enums.SensorTypeUnknown
	}
	if out.Subtype == "" {
		out.Subtype = enums.SensorSubtypeUnknown
	}
	if out.Formula == nil {
		out.Formula = new(string)
	}
	if out.Script == nil {
		out.Script = new(string)
	}
	if out.Mask == nil {
		out.Mask = []SensorMask{}
	}
	if out.Ranges == nil {
		out.Ranges = []SensorRange{}
	}
	if out.Headers == nil {
		out.Headers = []string{}
	}
	if out.CsvSeparator == "" {
		out.CsvSeparator = ","
	}
	if out.MaxHistorySearch == nil {
		def := DefaultSensorMaxHistorySearch
		out.MaxHistorySearch = &def
	}
	return json.Marshal(out)
}

// UnmarshalJSON decodes a Sensor applying the Python defaults for absent keys: type and subtype
// UNKNOWN, an empty formula and script, csv_separator "," and max_history_search of one minute.
// A null mask becomes an empty list.
func (s *Sensor) UnmarshalJSON(data []byte) error {
	type alias Sensor
	aux := alias{
		Type:         enums.SensorTypeUnknown,
		Subtype:      enums.SensorSubtypeUnknown,
		CsvSeparator: ",",
	}
	def := DefaultSensorMaxHistorySearch
	aux.MaxHistorySearch = &def
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.MaxHistorySearch == nil {
		aux.MaxHistorySearch = &def
	}
	*s = Sensor(aux)
	return nil
}
