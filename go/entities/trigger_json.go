package entities

import (
	"bytes"
	"encoding/json"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// nilIfZero returns nil for a nil or zero duration. Python's serializers for
// when_case_expires_delta, search_time_delta and locator_expires_delta return None for a falsy
// timedelta, so a zero duration is written as null.
func nilIfZero(d *types.Duration) *types.Duration {
	if d == nil || *d == 0 {
		return nil
	}
	return d
}

// MarshalJSON writes every field of the trigger the way Python's
// model_dump(mode="json", by_alias=True) does.
func (t Trigger) MarshalJSON() ([]byte, error) {
	type alias Trigger
	var kind *enums.TriggerKind
	if t.Type != "" {
		kind = &t.Type
	}
	manual := make([]map[string]any, len(t.ManualActionFields))
	for i, fields := range t.ManualActionFields {
		manual[i] = pyMap(fields)
	}
	out := struct {
		alias
		Type                 *enums.TriggerKind `json:"type"`
		Weekdays             []enums.Weekday    `json:"weekdays"`
		Parameters           []string           `json:"parameters"`
		ManualActionFields   []map[string]any   `json:"manual_action_fields"`
		WhenCaseExpiresDelta *types.Duration    `json:"when_case_expires_delta"`
		SearchTimeDelta      *types.Duration    `json:"search_time_delta"`
		LocatorExpiresDelta  *types.Duration    `json:"locator_expires_delta"`
		LocatorExpiresIds    []int64            `json:"locator_expires_triggers_ids"`
		LocatorGeofencesIds  []int64            `json:"locator_geofences_ids"`
	}{
		alias:                alias(t),
		Type:                 kind,
		Weekdays:             t.Weekdays,
		Parameters:           t.Parameters,
		ManualActionFields:   manual,
		WhenCaseExpiresDelta: nilIfZero(t.WhenCaseExpiresDelta),
		SearchTimeDelta:      nilIfZero(t.SearchTimeDelta),
		LocatorExpiresDelta:  nilIfZero(t.LocatorExpiresDelta),
		LocatorExpiresIds:    t.LocatorExpiresTriggersIds,
		LocatorGeofencesIds:  t.LocatorGeofencesIds,
	}
	if out.Weekdays == nil {
		out.Weekdays = []enums.Weekday{}
	}
	if out.Parameters == nil {
		out.Parameters = []string{}
	}
	if out.LocatorExpiresIds == nil {
		out.LocatorExpiresIds = []int64{}
	}
	if out.LocatorGeofencesIds == nil {
		out.LocatorGeofencesIds = []int64{}
	}
	return json.Marshal(out)
}

// UnmarshalJSON decodes a Trigger with the leniency of the Python model:
//   - a missing color key becomes DefaultTriggerColor (an explicit null stays nil);
//   - priority accepts an integer, a numeric value or string, and falls back to 0;
//   - manual_action_fields that is not a list becomes empty, and its numbers keep their literal
//     text (integers stay integers, floats stay floats);
//   - a null weekdays, parameters or id list becomes an empty slice.
func (t *Trigger) UnmarshalJSON(data []byte) error {
	type alias Trigger
	aux := struct {
		*alias
		Priority           json.RawMessage `json:"priority"`
		ManualActionFields json.RawMessage `json:"manual_action_fields"`
	}{alias: (*alias)(t)}
	*t = Trigger{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	if _, present := probe["color"]; !present {
		color := DefaultTriggerColor
		t.Color = &color
	}

	t.Priority = lenientPriority(aux.Priority)
	t.ManualActionFields = lenientManualFields(aux.ManualActionFields)
	return nil
}

// lenientPriority mirrors Trigger.validate_priority: ints pass, anything convertible with int()
// is converted, everything else is 0.
func lenientPriority(raw json.RawMessage) int {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 0
	}
	var i int
	if err := json.Unmarshal(raw, &i); err == nil {
		return i
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return int(f)
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		var parsed int
		if err := json.Unmarshal([]byte(text), &parsed); err == nil {
			return parsed
		}
	}
	return 0
}

// lenientManualFields decodes manual_action_fields keeping number literals; anything that is not
// a list of objects yields an empty list.
func lenientManualFields(raw json.RawMessage) []map[string]any {
	empty := []map[string]any{}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' {
		return empty
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var fields []map[string]any
	if err := dec.Decode(&fields); err != nil || fields == nil {
		return empty
	}
	return fields
}
