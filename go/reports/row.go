package reports

import (
	"encoding/json"
	"fmt"
)

// ReportRow is one data row of a report page.
type ReportRow struct {
	// Content holds the cells of the row, left to right.
	Content []ReportCol `json:"content"`
	// Compact marks the row as compact: it is grouped under the next non-compact row.
	Compact bool `json:"compact"`
}

// MarshalJSON implements json.Marshaler. An empty row is emitted with "content": [] rather than null.
func (r ReportRow) MarshalJSON() ([]byte, error) {
	type wire ReportRow

	w := wire(r)
	if w.Content == nil {
		w.Content = []ReportCol{}
	}

	return json.Marshal(w)
}

// UnmarshalJSON implements json.Unmarshaler. A missing content defaults to an empty list.
func (r *ReportRow) UnmarshalJSON(data []byte) error {
	fields, err := decodeFields(data)
	if err != nil {
		return fmt.Errorf("report row: %w", err)
	}

	out := ReportRow{Content: []ReportCol{}}
	if err := fields.decodeAll(target{"content", &out.Content}, target{"compact", &out.Compact}); err != nil {
		return fmt.Errorf("report row: %w", err)
	}

	*r = out
	return nil
}
