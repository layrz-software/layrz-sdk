package reports

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/reports/internal/xlsxcompat"
)

// Report is a report definition: a name and an ordered list of pages. Sheet order equals page order.
type Report struct {
	// Name is the name of the report, used to build the export file name. Its length should be less than 60
	// characters, which is not enforced.
	Name string `json:"name"`
	// Pages is the ordered list of pages.
	Pages []Page `json:"pages"`
}

// Filename returns the file name an export of the report gets at the instant now:
// "<sanitised report name>_<unix milliseconds>.xlsx". The name is sanitised like Python's
// pathvalidate.sanitize_filename. The instant is a parameter so the result is deterministic.
func (r Report) Filename(now time.Time) string {
	return xlsxcompat.SanitizeFilename(r.Name) + "_" + strconv.FormatInt(now.UnixMilli(), 10) + ".xlsx"
}

// reportWire is the JSON shape of a Report. It has no methods, so marshalling it does not recurse.
type reportWire struct {
	Name  string `json:"name"`
	Pages []Page `json:"pages"`
}

// MarshalJSON implements json.Marshaler. A report without pages is emitted with "pages": [] rather than null. Pages
// marshal through their own marshalers, so a ReportPage carries effective values.
func (r Report) MarshalJSON() ([]byte, error) {
	w := reportWire(r)
	if w.Pages == nil {
		w.Pages = []Page{}
	}

	return json.Marshal(w)
}

// UnmarshalJSON implements json.Unmarshaler. Every page decodes as a *ReportPage and is validated: a custom page
// carries a callback and has no JSON form that can be read back. Missing pages default to an empty list.
func (r *Report) UnmarshalJSON(data []byte) error {
	out, err := decodeReport(data)
	if err != nil {
		if out.Name == "" {
			return fmt.Errorf("report: %w", err)
		}

		return fmt.Errorf("report %q: %w", out.Name, err)
	}

	*r = out
	return nil
}

// decodeReport decodes one report object. On error the returned report carries the name when it was read.
func decodeReport(data []byte) (Report, error) {
	fields, err := decodeFields(data)
	if err != nil {
		return Report{}, err
	}

	out := Report{Pages: []Page{}}
	if err := fields.decodeRequired("name", &out.Name); err != nil {
		return Report{}, err
	}

	var pages []*ReportPage
	if err := fields.decode("pages", &pages); err != nil {
		return out, err
	}

	for i, p := range pages {
		if p == nil {
			return out, fmt.Errorf("%w: page %d must not be null", ErrInvalidJSON, i)
		}

		out.Pages = append(out.Pages, p)
	}

	return out, nil
}
