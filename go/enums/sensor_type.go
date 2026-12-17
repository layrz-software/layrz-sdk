package enums

// SensorType is the kind of a sensor, mirroring the Python SensorType enum.
type SensorType string

const (
	// SensorTypeConstant is a sensor with a constant value.
	SensorTypeConstant SensorType = "CONSTANT"
	// SensorTypeAccumulator is a sensor that accumulates values over time.
	SensorTypeAccumulator SensorType = "ACCUMULATOR"
	// SensorTypeUnpack is a sensor that unpacks a value from a payload.
	SensorTypeUnpack SensorType = "UNPACK"
	// SensorTypeAuthentication is a sensor used to authenticate drivers, passengers or operators.
	SensorTypeAuthentication SensorType = "AUTHENTICATION"
	// SensorTypeImage is a sensor whose value is an image.
	SensorTypeImage SensorType = "IMAGE"
	// SensorTypeLambda is a sensor computed with an LCL formula.
	SensorTypeLambda SensorType = "LAMBDA"
	// SensorTypeScript is a sensor computed with a script.
	SensorTypeScript SensorType = "SCRIPT"
	// SensorTypeDynamic is a sensor computed with a dynamic script.
	SensorTypeDynamic SensorType = "DYNAMIC"
	// SensorTypeUnknown is the default type, used when the type is not known.
	SensorTypeUnknown SensorType = "UNKNOWN"
)

// IsValid reports whether the type is one of the known sensor types.
func (t SensorType) IsValid() bool {
	switch t {
	case SensorTypeConstant, SensorTypeAccumulator, SensorTypeUnpack, SensorTypeAuthentication,
		SensorTypeImage, SensorTypeLambda, SensorTypeScript, SensorTypeDynamic, SensorTypeUnknown:
		return true
	}
	return false
}

// SensorSubtype is the subtype of a sensor, mirroring the Python SensorSubtype enum.
type SensorSubtype string

const (
	// SensorSubtypeRaw is a raw value.
	SensorSubtypeRaw SensorSubtype = "RAW"
	// SensorSubtypeInterval is an interval value.
	SensorSubtypeInterval SensorSubtype = "INTERVAL"
	// SensorSubtypeCondition is a condition value.
	SensorSubtypeCondition SensorSubtype = "CONDITION"
	// SensorSubtypeMessage is a message value.
	SensorSubtypeMessage SensorSubtype = "MESSAGE"
	// SensorSubtypeDriver is a driver authentication value.
	SensorSubtypeDriver SensorSubtype = "DRIVER"
	// SensorSubtypePassenger is a passenger authentication value.
	SensorSubtypePassenger SensorSubtype = "PASSENGER"
	// SensorSubtypeOperator is an operator authentication value.
	SensorSubtypeOperator SensorSubtype = "OPERATOR"
	// SensorSubtypeCsv is a CSV value.
	SensorSubtypeCsv SensorSubtype = "CSV"
	// SensorSubtypeJson is a JSON value.
	SensorSubtypeJson SensorSubtype = "JSON"
	// SensorSubtypeXml is an XML value.
	SensorSubtypeXml SensorSubtype = "XML"
	// SensorSubtypeBase64 is a Base64 value.
	SensorSubtypeBase64 SensorSubtype = "BASE64"
	// SensorSubtypeFlespi is a Flespi value.
	SensorSubtypeFlespi SensorSubtype = "FLESPI"
	// SensorSubtypeLayrz is a Layrz value.
	SensorSubtypeLayrz SensorSubtype = "LAYRZ"
	// SensorSubtypeUnused is an unused value.
	SensorSubtypeUnused SensorSubtype = "UNUSED"
	// SensorSubtypePython is a Python script value.
	SensorSubtypePython SensorSubtype = "PYTHON"
	// SensorSubtypeV8 is a V8 script value.
	SensorSubtypeV8 SensorSubtype = "V8"
	// SensorSubtypeUnknown is the default subtype, used when the subtype is not known.
	SensorSubtypeUnknown SensorSubtype = "UNKNOWN"
)

// IsValid reports whether the subtype is one of the known sensor subtypes.
func (s SensorSubtype) IsValid() bool {
	switch s {
	case SensorSubtypeRaw, SensorSubtypeInterval, SensorSubtypeCondition, SensorSubtypeMessage,
		SensorSubtypeDriver, SensorSubtypePassenger, SensorSubtypeOperator, SensorSubtypeCsv,
		SensorSubtypeJson, SensorSubtypeXml, SensorSubtypeBase64, SensorSubtypeFlespi,
		SensorSubtypeLayrz, SensorSubtypeUnused, SensorSubtypePython, SensorSubtypeV8,
		SensorSubtypeUnknown:
		return true
	}
	return false
}
