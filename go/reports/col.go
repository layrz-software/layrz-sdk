package reports

import (
	"encoding/json"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// DefaultDatetimeFormat is the default strftime pattern of DATETIME cells.
const DefaultDatetimeFormat = "%Y-%m-%d %H:%M:%S"

// ReportCol is one data cell of a report row.
//
// The zero value of Color, Align, DataType and DatetimeFormat means "use the default": use the Effective accessors
// to read the value that applies. As a consequence an empty Color or DatetimeFormat cannot be told apart from an
// unset one.
type ReportCol struct {
	// Content is the cell content. How it is converted depends on DataType.
	Content any `json:"content"`
	// Color is the background colour, as a hex string. Defaults to DefaultColor.
	Color string `json:"color"`
	// TextColor is ignored by the exporters, which always compute the text colour from Color.
	//
	// Deprecated: the algorithm calculates the right text colour instead.
	TextColor *string `json:"text_color"`
	// Align is the horizontal text alignment. Defaults to enums.TextAlignmentLeft.
	Align enums.TextAlignment `json:"align"`
	// DataType selects how Content is converted. Defaults to DataTypeStr.
	DataType ReportDataType `json:"data_type"`
	// DatetimeFormat is a Python strftime pattern, used by DataTypeDatetime. Defaults to DefaultDatetimeFormat.
	DatetimeFormat string `json:"datetime_format"`
	// CurrencySymbol prefixes the value of DataTypeCurrency cells.
	CurrencySymbol string `json:"currency_symbol"`
	// Bold renders the cell in bold.
	Bold bool `json:"bold"`
	// Lock marks the cell as locked. Any locked cell protects the whole sheet.
	Lock bool `json:"lock"`
}

// NewReportCol returns a cell holding content with every default filled in.
func NewReportCol(content any) ReportCol {
	return ReportCol{
		Content:        content,
		Color:          DefaultColor,
		Align:          enums.TextAlignmentLeft,
		DataType:       DataTypeStr,
		DatetimeFormat: DefaultDatetimeFormat,
	}
}

// EffectiveColor returns the background colour, falling back to DefaultColor when unset.
func (c ReportCol) EffectiveColor() string {
	if c.Color == "" {
		return DefaultColor
	}

	return c.Color
}

// EffectiveAlign returns the text alignment, falling back to left when unset.
func (c ReportCol) EffectiveAlign() enums.TextAlignment {
	if c.Align == "" {
		return enums.TextAlignmentLeft
	}

	return c.Align
}

// EffectiveDataType returns the data type, falling back to DataTypeStr when unset.
func (c ReportCol) EffectiveDataType() ReportDataType {
	if c.DataType == "" {
		return DataTypeStr
	}

	return c.DataType
}

// EffectiveDatetimeFormat returns the strftime pattern, falling back to DefaultDatetimeFormat when unset.
func (c ReportCol) EffectiveDatetimeFormat() string {
	if c.DatetimeFormat == "" {
		return DefaultDatetimeFormat
	}

	return c.DatetimeFormat
}

// MarshalJSON implements json.Marshaler. It emits the effective value of every field, so defaults are always
// explicit in the output.
func (c ReportCol) MarshalJSON() ([]byte, error) {
	type wire ReportCol

	return json.Marshal(wire{
		Content:        c.Content,
		Color:          c.EffectiveColor(),
		TextColor:      c.TextColor,
		Align:          c.EffectiveAlign(),
		DataType:       c.EffectiveDataType(),
		DatetimeFormat: c.EffectiveDatetimeFormat(),
		CurrencySymbol: c.CurrencySymbol,
		Bold:           c.Bold,
		Lock:           c.Lock,
	})
}

// UnmarshalJSON implements json.Unmarshaler. Missing fields take their defaults and content is decoded with
// json.Number so large integers survive. An unknown data_type or align is rejected.
func (c *ReportCol) UnmarshalJSON(data []byte) error {
	out, err := decodeCol(data)
	if err != nil {
		return fmt.Errorf("report col: %w", err)
	}

	*c = out
	return nil
}

// decodeCol decodes one cell object, applying the defaults.
func decodeCol(data []byte) (ReportCol, error) {
	fields, err := decodeFields(data)
	if err != nil {
		return ReportCol{}, err
	}

	out := NewReportCol(nil)
	if err := fields.decodeContent(&out.Content); err != nil {
		return ReportCol{}, err
	}

	if err := fields.decodeAll(
		target{"color", &out.Color}, target{"align", &out.Align}, target{"data_type", &out.DataType},
		target{"datetime_format", &out.DatetimeFormat}, target{"currency_symbol", &out.CurrencySymbol},
		target{"bold", &out.Bold}, target{"lock", &out.Lock},
	); err != nil {
		return ReportCol{}, err
	}

	if err := fields.decodeNullable("text_color", &out.TextColor); err != nil {
		return ReportCol{}, err
	}

	return out, nil
}
