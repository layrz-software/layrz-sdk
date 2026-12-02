package entities

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func protocolDevice(protocol int64) *Device {
	return &Device{Id: 1, Ident: "abc", ProtocolId: &protocol}
}

func TestDeviceMessageFromMapTimestampTypes(t *testing.T) {
	t.Log("Running tests for DeviceMessageFromMap timestamp type handling")
	accepted := map[string]struct {
		in       any
		wantSecs float64
	}{
		"float64":         {1700000000.123456, 1700000000.123},
		"float32":         {float32(1700000000), 1700000000},
		"int":             {1700000000, 1700000000},
		"int32":           {int32(1700000000), 1700000000},
		"int64":           {int64(1700000000), 1700000000},
		"json.Number int": {json.Number("1700000000"), 1700000000},
		"json.Number flt": {json.Number("1700000000.123456"), 1700000000.123},
		"zero":            {0, 0},
		"max year 9999":   {253402300799, 253402300799},
	}
	for name, c := range accepted {
		data := map[string]any{"timestamp": c.in}
		msg, err := DeviceMessageFromMap(&data, protocolDevice(5))
		if err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
			continue
		}
		if got := secondsOf(msg.ReceivedAt()); math.Abs(got-c.wantSecs) > 1e-9 {
			t.Errorf("%s: received_at = %v, want %v", name, got, c.wantSecs)
		}
	}

	rejected := map[string]any{
		"string":               "1700000000",
		"bool true":            true,
		"bool false":           false,
		"nil":                  nil,
		"milliseconds":         int64(1700000000123),
		"json.Number ms":       json.Number("1700000000123"),
		"negative":             -1.5,
		"negative json.Number": json.Number("-1"),
		"year 10000":           253402300800,
		"NaN":                  math.NaN(),
		"Inf":                  math.Inf(1),
		"bad json.Number":      json.Number("abc"),
		"slice":                []any{1},
	}
	for name, in := range rejected {
		data := map[string]any{"timestamp": in}
		if _, err := DeviceMessageFromMap(&data, protocolDevice(5)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDeviceMessageFromMapTimestampMissingUsesNow(t *testing.T) {
	t.Log("Running tests for DeviceMessageFromMap without timestamp ignoring received_at/server.timestamp")
	data := map[string]any{"received_at": 1.0, "server.timestamp": 2.0}
	msg, err := DeviceMessageFromMap(&data, protocolDevice(5))
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(msg.ReceivedAt()) > 5*time.Second {
		t.Errorf("expected now, got %v", msg.ReceivedAt())
	}
	if _, ok := msg.Payload["received_at"]; !ok {
		t.Error("received_at is not a rejected key and must stay in the payload")
	}
	if _, ok := msg.Payload["server.timestamp"]; ok {
		t.Error("server.timestamp is a rejected key and must not reach the payload")
	}
}

func TestDeviceMessageFromMapProtocolIdZero(t *testing.T) {
	t.Log("Running tests for DeviceMessageFromMap with protocol_id 0")
	data := map[string]any{}
	if _, err := DeviceMessageFromMap(&data, protocolDevice(0)); err == nil {
		t.Error("expected an error for protocol_id 0")
	}
	if _, err := DeviceMessageFromMap(&data, &Device{}); err == nil {
		t.Error("expected an error for nil protocol_id")
	}
}

func TestDeviceMessageFromMapUseNumber(t *testing.T) {
	t.Log("Running tests for DeviceMessageFromMap with json.Number input")
	raw := `{"timestamp": 1700000000.123456, "big": 9007199254740993, "position.latitude": 19.4326,
		"position.longitude": -99, "position.satellites": 11, "position.flag": true, "position.a.b": 1.5,
		"position.name": "x"}`
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var data map[string]any
	if err := dec.Decode(&data); err != nil {
		t.Fatal(err)
	}
	msg, err := DeviceMessageFromMap(&data, protocolDevice(5))
	if err != nil {
		t.Fatal(err)
	}

	if got := msg.Payload["big"]; got != json.Number("9007199254740993") {
		t.Errorf("large integer must pass through untouched, got %#v", got)
	}
	out, _ := json.Marshal(msg)
	var back map[string]json.RawMessage
	_ = json.Unmarshal(out, &back)
	var payload map[string]json.RawMessage
	_ = json.Unmarshal(back["payload"], &payload)
	if string(payload["big"]) != "9007199254740993" {
		t.Errorf("marshaled big = %s", payload["big"])
	}

	want := map[string]any{
		"latitude":   19.4326,
		"longitude":  int64(-99),
		"satellites": int64(11),
		"a.b":        1.5,
	}
	if len(msg.Position) != len(want) {
		t.Errorf("position = %#v, want %#v (bool and string values must be dropped)", msg.Position, want)
	}
	for k, v := range want {
		if msg.Position[k] != v {
			t.Errorf("position[%q] = %#v, want %#v", k, msg.Position[k], v)
		}
	}
	if _, ok := msg.Position["flag"]; ok {
		t.Error("bool position values must be dropped (divergence: Python coerces them)")
	}
	if got := msg.PointGis(); got == nil || *got != "POINT(-99 19.4326)" {
		t.Errorf("PointGis = %v", got)
	}
}

func TestReceivedAtFromUuidV7String(t *testing.T) {
	t.Log("Running tests for ReceivedAt with a UUIDv7 string id")
	id := "018bcfe5-687b-7000-8000-000000000000"
	msg := DeviceMessage{Id: &id}
	if got := msg.ReceivedAt().UnixMilli(); got != 1700000000123 {
		t.Errorf("ReceivedAt = %d ms, want 1700000000123", got)
	}
}
