package reports

import (
	"encoding/json"
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

// DefaultColor is the default background colour of headers and cells.
const DefaultColor = "#ffffff"

// ReportHeader is one header cell of a report page.
//
// The zero value of Color, Align, Colspan and Rowspan means "use the default": use the Effective accessors to read
// the value that applies. As a consequence an empty Color cannot be told apart from an unset one.
type ReportHeader struct {
	// Content is the header content. It is written to the sheet through the same type dispatch as data cells.
	Content any `json:"content"`
	// Color is the background colour, as a hex string. Defaults to DefaultColor.
	Color string `json:"color"`
	// Align is the horizontal text alignment. Defaults to enums.TextAlignmentCenter.
	Align enums.TextAlignment `json:"align"`
	// Bold renders the header in bold.
	Bold bool `json:"bold"`
	// Colspan is the number of columns the header spans. Defaults to 1; negative values are rejected by Validate.
	Colspan int `json:"colspan"`
	// Rowspan is the number of header rows the header spans. Defaults to 1; negative values are rejected by Validate.
	Rowspan int `json:"rowspan"`
}

// NewReportHeader returns a header holding content with every default filled in.
func NewReportHeader(content any) ReportHeader {
	return ReportHeader{
		Content: content,
		Color:   DefaultColor,
		Align:   enums.TextAlignmentCenter,
		Colspan: 1,
		Rowspan: 1,
	}
}

// EffectiveColor returns the background colour, falling back to DefaultColor when unset.
func (h ReportHeader) EffectiveColor() string {
	if h.Color == "" {
		return DefaultColor
	}

	return h.Color
}

// EffectiveAlign returns the text alignment, falling back to centre when unset.
func (h ReportHeader) EffectiveAlign() enums.TextAlignment {
	if h.Align == "" {
		return enums.TextAlignmentCenter
	}

	return h.Align
}

// EffectiveColspan returns the column span, which is 1 when unset.
func (h ReportHeader) EffectiveColspan() int {
	if h.Colspan < 1 {
		return 1
	}

	return h.Colspan
}

// EffectiveRowspan returns the row span, which is 1 when unset.
func (h ReportHeader) EffectiveRowspan() int {
	if h.Rowspan < 1 {
		return 1
	}

	return h.Rowspan
}

// checkSpans rejects negative spans, the Go counterpart of the Python `ge=1` constraint (zero means unset).
func (h ReportHeader) checkSpans() error {
	if h.Colspan < 0 {
		return newError(ErrInvalidSpan, "Header %s declares colspan=%d, which must be at least 1",
			quote(h.Content), h.Colspan)
	}

	if h.Rowspan < 0 {
		return newError(ErrInvalidSpan, "Header %s declares rowspan=%d, which must be at least 1",
			quote(h.Content), h.Rowspan)
	}

	return nil
}

// MarshalJSON implements json.Marshaler. It emits the effective value of every field, so defaults are always
// explicit in the output.
func (h ReportHeader) MarshalJSON() ([]byte, error) {
	type wire ReportHeader

	return json.Marshal(wire{
		Content: h.Content,
		Color:   h.EffectiveColor(),
		Align:   h.EffectiveAlign(),
		Bold:    h.Bold,
		Colspan: h.EffectiveColspan(),
		Rowspan: h.EffectiveRowspan(),
	})
}

// UnmarshalJSON implements json.Unmarshaler. Missing fields take their defaults, content is decoded with
// json.Number so large integers survive, and an explicit colspan or rowspan below 1 is rejected.
func (h *ReportHeader) UnmarshalJSON(data []byte) error {
	out, err := decodeHeader(data)
	if err != nil {
		return fmt.Errorf("report header: %w", err)
	}

	*h = out
	return nil
}

// decodeHeader decodes one header object, applying the defaults and the span constraints.
func decodeHeader(data []byte) (ReportHeader, error) {
	fields, err := decodeFields(data)
	if err != nil {
		return ReportHeader{}, err
	}

	out := NewReportHeader(nil)
	if err := fields.decodeContent(&out.Content); err != nil {
		return ReportHeader{}, err
	}

	if err := fields.decodeAll(
		target{"color", &out.Color}, target{"align", &out.Align}, target{"bold", &out.Bold},
		target{"colspan", &out.Colspan}, target{"rowspan", &out.Rowspan},
	); err != nil {
		return ReportHeader{}, err
	}

	if _, ok := fields["colspan"]; ok && out.Colspan < 1 {
		return ReportHeader{}, newError(ErrInvalidSpan, "colspan must be at least 1, got %d", out.Colspan)
	}

	if _, ok := fields["rowspan"]; ok && out.Rowspan < 1 {
		return ReportHeader{}, newError(ErrInvalidSpan, "rowspan must be at least 1, got %d", out.Rowspan)
	}

	return out, nil
}
