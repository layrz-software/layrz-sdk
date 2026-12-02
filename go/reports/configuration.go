package reports

import "fmt"

// ReportConfiguration is the configuration entity of a report. The engine does not use it; it is kept for parity
// with the Python SDK.
type ReportConfiguration struct {
	// Title is the report title. It is required when decoding JSON.
	Title string `json:"title"`
	// PagesCount is the number of pages in the report. It is required when decoding JSON.
	PagesCount int `json:"pages_count"`
}

// UnmarshalJSON implements json.Unmarshaler. Like the Python model, it requires both title and pages_count: a missing
// member, a null or a value of the wrong type returns an error wrapping ErrInvalidJSON. Unknown members are ignored.
// The Python model has no aliases, so the member names are exactly title and pages_count.
func (c *ReportConfiguration) UnmarshalJSON(data []byte) error {
	fields, err := decodeFields(data)
	if err != nil {
		return fmt.Errorf("report configuration: %w", err)
	}

	var out ReportConfiguration
	if err := fields.decodeRequired("title", &out.Title); err != nil {
		return fmt.Errorf("report configuration: %w", err)
	}

	if err := fields.decodeRequired("pages_count", &out.PagesCount); err != nil {
		return fmt.Errorf("report configuration: %w", err)
	}

	*c = out

	return nil
}
