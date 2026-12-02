package entities

// Device represents a device entity.
type Device struct {
	// Unique identifier of the device.
	Id int64 `json:"id"`
	// Name of the device.
	Name string `json:"name"`
	// Unique ident of the device. Depending of the protocol, it can be IMEI, MAC address, etc.
	Ident string `json:"ident"`
	// Optional protocol ID associated with the device. Can be nil depending of the context.
	// Serialized as null when nil.
	ProtocolId *int64 `json:"protocol_id"`
	// Protocol name associated with the device.
	Protocol string `json:"protocol"`
	// Optional hardware model name of the device (e.g. MST01). Nil when the device has no model.
	// Omitted from the JSON output when nil, which matches Python layrz_sdk 4.2.11 (no model field).
	Model *string `json:"model,omitempty"`
	// Indicates if the device is the primary device for the asset.
	IsPrimary bool `json:"is_primary"`
	// Optional Modbus configuration for the device. Can be nil if not applicable.
	// Serialized as null when nil.
	Modbus *ModbusConfig `json:"modbus"`
}
