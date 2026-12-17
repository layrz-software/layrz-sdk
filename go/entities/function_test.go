package entities

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFunctionRoundTrip(t *testing.T) {
	raw := `{"id":3,"name":"fn","maximum_time":90.5,"minutes_delta":300.0,"external_identifiers":["a"],` +
		`"credentials":{"k":"v"},"assets":[],"owner_id":null,"algorithm_id":9}`
	var fn Function
	if err := json.Unmarshal([]byte(raw), &fn); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fn.ID != 3 || fn.AlgorithmID != 9 || fn.OwnerID != nil {
		t.Fatalf("unexpected scalar fields: %+v", fn)
	}
	if got := time.Duration(*fn.MaximumTime); got != 90500*time.Millisecond {
		t.Errorf("maximum_time = %v", got)
	}
	if got := time.Duration(*fn.MinutesDelta); got != 5*time.Minute {
		t.Errorf("minutes_delta = %v", got)
	}
	out, err := json.Marshal(fn)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var a, b map[string]any
	_ = json.Unmarshal([]byte(raw), &a)
	_ = json.Unmarshal(out, &b)
	for k, v := range a {
		if bv, ok := b[k]; !ok || !jsonEqual(v, bv) {
			t.Errorf("key %q: want %v got %v", k, v, bv)
		}
	}
}

func TestFunctionNullDurations(t *testing.T) {
	var fn Function
	if err := json.Unmarshal([]byte(`{"id":1,"name":"x","maximum_time":null,"algorithm_id":1}`), &fn); err != nil {
		t.Fatal(err)
	}
	if fn.MaximumTime != nil || fn.MinutesDelta != nil {
		t.Error("expected nil durations")
	}
	out, _ := json.Marshal(fn)
	var m map[string]any
	_ = json.Unmarshal(out, &m)
	if v, ok := m["maximum_time"]; !ok || v != nil {
		t.Errorf("maximum_time should be null, got %v", v)
	}
}

func TestAtsDensityTemperatureNilAndZero(t *testing.T) {
	var e AtsEntry
	if err := json.Unmarshal([]byte(`{"id":1,"density":0,"temperature":null}`), &e); err != nil {
		t.Fatal(err)
	}
	if e.Density == nil || *e.Density != 0 || e.Temperature != nil {
		t.Errorf("density/temperature not preserved: %+v", e)
	}
}

func TestAtsPossibleEntryIDAndReceptionIsCalculated(t *testing.T) {
	var p AtsPossibleEntry
	if err := json.Unmarshal([]byte(`{"id":7,"start_at":1700000000.0}`), &p); err != nil || p.ID != 7 {
		t.Fatalf("possible entry: %v %+v", err, p)
	}
	var r AtsReception
	if err := json.Unmarshal([]byte(`{"id":1,"is_calculated":true}`), &r); err != nil || !r.IsCalculated {
		t.Fatalf("reception: %v %+v", err, r)
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
