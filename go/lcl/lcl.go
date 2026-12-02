package lcl

import (
	"errors"
	"fmt"
)

// Input is everything LclCore receives: the script plus the data the functions read from.
type Input struct {
	// Script is the Python expression to evaluate.
	Script string
	// Sensors holds the computed sensor values read by GET_SENSOR and IS_SENSOR_PRESENT.
	Sensors *Dict
	// PreviousSensors holds the sensor values of the previous message read by GET_PREVIOUS_SENSOR.
	PreviousSensors *Dict
	// Payload holds the message parameters read by GET_PARAM and IS_PARAMETER_PRESENT.
	Payload *Dict
	// AssetConstants holds distanceTraveled, timeElapsed and primaryDevice.
	AssetConstants *Dict
	// CustomFields holds the asset custom fields read by GET_CUSTOM_FIELD.
	CustomFields *Dict
	// SDKVersion is the version reported by VERSION().
	SDKVersion string
}

// Core evaluates one LCL script. It mirrors layrz_sdk.lcl.LclCore.
type Core struct {
	eng    *engine
	script string
}

// New creates a Core. Nil dictionaries in the input behave as empty ones.
func New(in Input) *Core {
	orEmpty := func(d *Dict) *Dict {
		if d == nil {
			return NewDict()
		}
		return d
	}
	return &Core{
		script: in.Script,
		eng: &engine{
			payload:         orEmpty(in.Payload),
			sensors:         orEmpty(in.Sensors),
			previousSensors: orEmpty(in.PreviousSensors),
			assetConstants:  orEmpty(in.AssetConstants),
			customFields:    orEmpty(in.CustomFields),
			sdkVersion:      in.SDKVersion,
		},
	}
}

// Perform evaluates the script and returns the result as JSON text, or the JSON string
// "Invalid arguments - <error>" when evaluation raises, exactly like LclCore.perform().
func (c *Core) Perform() (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = invalidArguments(fmt.Sprintf("internal error: %v", r))
		}
	}()
	n, err := parseScript(c.script)
	if err != nil {
		return invalidArguments(err.Error())
	}
	v, err := c.eng.eval(n)
	if err != nil {
		return invalidArguments(err.Error())
	}
	text, err := Dumps(v)
	if err != nil {
		return invalidArguments(err.Error())
	}
	return text
}

// InvalidArguments renders the JSON error string "Invalid arguments - <msg>".
func InvalidArguments(msg string) string {
	return invalidArguments(msg)
}

// invalidArguments renders the error result the Python implementation returns for any exception.
func invalidArguments(msg string) string {
	return dumpStringValue("Invalid arguments - " + msg)
}

// PerformJSON runs a script described by the C ABI request document:
//
//	{"script": str, "sensors": {}, "previous_sensors": {}, "payload": {}, "asset_constants": {},
//	 "custom_fields": {}, "sdk_version": str}
//
// A malformed document yields the JSON string "Invalid arguments - <reason>".
func PerformJSON(data []byte) string {
	in, err := ParseInput(data)
	if err != nil {
		return invalidArguments(err.Error())
	}
	return New(in).Perform()
}

// ParseInput decodes the request document used by PerformJSON.
func ParseInput(data []byte) (Input, error) {
	root, err := DecodeJSON(data)
	if err != nil {
		return Input{}, err
	}
	obj, ok := root.(*Dict)
	if !ok {
		return Input{}, errors.New("request must be a JSON object")
	}
	var in Input
	if v, found := obj.Get("script"); found && v != nil {
		s, isStr := v.(string)
		if !isStr {
			return Input{}, errors.New("eval() arg 1 must be a string, bytes or code object")
		}
		in.Script = s
	}
	if v, found := obj.Get("sdk_version"); found {
		if s, isStr := v.(string); isStr {
			in.SDKVersion = s
		}
	}
	fields := map[string]**Dict{
		"sensors": &in.Sensors, "previous_sensors": &in.PreviousSensors, "payload": &in.Payload,
		"asset_constants": &in.AssetConstants, "custom_fields": &in.CustomFields,
	}
	for name, dst := range fields {
		v, found := obj.Get(name)
		if !found || v == nil {
			continue
		}
		d, isDict := v.(*Dict)
		if !isDict {
			return Input{}, fmt.Errorf("%s must be a JSON object", name)
		}
		*dst = d
	}
	return in, nil
}
