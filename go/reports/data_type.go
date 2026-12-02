package reports

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ReportDataType is the data type of a report cell. It drives how the content of a ReportCol is converted when the
// report is exported.
type ReportDataType string

const (
	// DataTypeStr renders the content as text.
	DataTypeStr ReportDataType = "str"
	// DataTypeInt renders the content as an integer.
	DataTypeInt ReportDataType = "int"
	// DataTypeFloat renders the content as a floating point number.
	DataTypeFloat ReportDataType = "float"
	// DataTypeDatetime renders a time.Time with the cell's strftime pattern.
	DataTypeDatetime ReportDataType = "datetime"
	// DataTypeBool renders the content as a boolean.
	DataTypeBool ReportDataType = "bool"
	// DataTypeCurrency renders a number prefixed with the cell's currency symbol.
	DataTypeCurrency ReportDataType = "currency"
)

// Name returns the upper-case member name of the data type (for example "STR"), which is the form the JSON exporter
// writes. Serialising the model itself uses the lower-case value instead.
func (d ReportDataType) Name() string {
	return strings.ToUpper(string(d))
}

// valid reports whether d is one of the declared data types.
func (d ReportDataType) valid() bool {
	switch d {
	case DataTypeStr, DataTypeInt, DataTypeFloat, DataTypeDatetime, DataTypeBool, DataTypeCurrency:
		return true
	default:
		return false
	}
}

// UnmarshalJSON implements json.Unmarshaler. The match is exact and case-sensitive, like the Python enum, and an
// unknown value is rejected.
func (d *ReportDataType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("%w: data_type: %w", ErrInvalidJSON, err)
	}

	v := ReportDataType(s)
	if !v.valid() {
		return fmt.Errorf("%w: unknown data_type %q", ErrInvalidJSON, s)
	}

	*d = v
	return nil
}
