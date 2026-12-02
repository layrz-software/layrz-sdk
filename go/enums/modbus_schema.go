package enums

// ModbusSchema defines the schema type for Modbus parameters.
type ModbusSchema string

const (
	// ModbusSchemaSingle indicates a single schema, aka, one parameter per read.
	ModbusSchemaSingle ModbusSchema = "SINGLE"
	// ModbusSchemaMultiple indicates a multiple schema, aka, multiple parameters per read.
	ModbusSchemaMultiple ModbusSchema = "MULTIPLE"
)

// IsValid reports whether the schema is one of the known Modbus schemas.
func (s ModbusSchema) IsValid() bool {
	return s == ModbusSchemaSingle || s == ModbusSchemaMultiple
}
