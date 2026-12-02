package reports

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// fieldSet is a JSON object split into its raw members, which lets the decoders tell a missing field (take the
// default) from an explicit null (an error for non-nullable fields), like the Python models do.
type fieldSet map[string]json.RawMessage

// decodeFields splits data, which must be a JSON object, into its members. Unknown members are kept and ignored by
// the callers, matching the default behaviour of the Python models.
func decodeFields(data []byte) (fieldSet, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}

	if m == nil {
		return nil, fmt.Errorf("%w: expected an object, got null", ErrInvalidJSON)
	}

	return m, nil
}

// decodeNumber decodes raw into dst with json.Number enabled, so numeric content keeps its literal form.
func decodeNumber(raw json.RawMessage, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	return dec.Decode(dst)
}

// isNull reports whether raw is the JSON null literal.
func isNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// fieldError reports that the member key could not be decoded.
func fieldError(key string, err error) error {
	return fmt.Errorf("%w: field %q: %w", ErrInvalidJSON, key, err)
}

// requiredError reports that the member key is missing.
func requiredError(key string) error {
	return fmt.Errorf("%w: field %q is required", ErrInvalidJSON, key)
}

// decode fills dst from the member key when it is present. A missing member leaves dst untouched, an explicit null is
// an error.
func (f fieldSet) decode(key string, dst any) error {
	raw, ok := f[key]
	if !ok {
		return nil
	}

	if isNull(raw) {
		return fmt.Errorf("%w: field %q must not be null", ErrInvalidJSON, key)
	}

	if err := decodeNumber(raw, dst); err != nil {
		return fmt.Errorf("%w: field %q: %w", ErrInvalidJSON, key, err)
	}

	return nil
}

// target pairs a JSON member name with the value it decodes into.
type target struct {
	key string
	dst any
}

// decodeAll runs decode for every target, in order, and stops at the first error.
func (f fieldSet) decodeAll(targets ...target) error {
	for _, t := range targets {
		if err := f.decode(t.key, t.dst); err != nil {
			return err
		}
	}

	return nil
}

// decodeRequired is decode for a member that has no default.
func (f fieldSet) decodeRequired(key string, dst any) error {
	if _, ok := f[key]; !ok {
		return requiredError(key)
	}

	return f.decode(key, dst)
}

// decodeNullable is decode for a member whose type is a pointer: null and a missing member both leave it nil.
func (f fieldSet) decodeNullable(key string, dst any) error {
	raw, ok := f[key]
	if !ok || isNull(raw) {
		return nil
	}

	if err := decodeNumber(raw, dst); err != nil {
		return fieldError(key, err)
	}

	return nil
}

// decodeContent decodes the required "content" member into dst. Unlike the other members it may be null.
func (f fieldSet) decodeContent(dst *any) error {
	raw, ok := f["content"]
	if !ok {
		return requiredError("content")
	}

	if err := decodeNumber(raw, dst); err != nil {
		return fieldError("content", err)
	}

	return nil
}

// pageWire is the JSON shape of a ReportPage. It has no methods, so marshalling it does not recurse.
type pageWire struct {
	Name         string           `json:"name"`
	Headers      []ReportHeader   `json:"headers"`
	HeaderRows   [][]ReportHeader `json:"header_rows"`
	Rows         []ReportRow      `json:"rows"`
	FreezeHeader bool             `json:"freeze_header"`
}

// MarshalJSON implements json.Marshaler. Empty lists are emitted as [] rather than null, and every header and cell
// carries its effective values. A page that has not been validated is emitted as it is; call Validate first to get
// the Headers mirrored from HeaderRows.
func (p ReportPage) MarshalJSON() ([]byte, error) {
	w := pageWire(p)

	if w.Headers == nil {
		w.Headers = []ReportHeader{}
	}

	if w.HeaderRows == nil {
		w.HeaderRows = [][]ReportHeader{}
	}

	if w.Rows == nil {
		w.Rows = []ReportRow{}
	}

	return json.Marshal(w)
}

// UnmarshalJSON implements json.Unmarshaler. Missing lists default to empty, and the decoded page is validated, so
// a page that decodes successfully is always consistent (hole, overlap and span errors surface here), with Headers
// derived from HeaderRows when only the latter was given.
func (p *ReportPage) UnmarshalJSON(data []byte) error {
	out, err := decodePage(data)
	if err != nil {
		if out.Name == "" {
			return fmt.Errorf("report page: %w", err)
		}

		return fmt.Errorf("report page %q: %w", out.Name, err)
	}

	*p = out
	return nil
}

// decodePage decodes and validates one page object. On error the returned page carries the name when it was read.
func decodePage(data []byte) (ReportPage, error) {
	fields, err := decodeFields(data)
	if err != nil {
		return ReportPage{}, err
	}

	out := ReportPage{Headers: []ReportHeader{}, HeaderRows: [][]ReportHeader{}, Rows: []ReportRow{}}
	if err := fields.decodeRequired("name", &out.Name); err != nil {
		return ReportPage{}, err
	}

	if err := fields.decodeAll(
		target{"headers", &out.Headers}, target{"header_rows", &out.HeaderRows},
		target{"rows", &out.Rows}, target{"freeze_header", &out.FreezeHeader},
	); err != nil {
		return out, err
	}

	err = out.Validate()

	return out, err
}
