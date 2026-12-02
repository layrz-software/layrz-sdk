package entities

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

func TestMessagesMarshalPythonFloats(t *testing.T) {
	t.Log("Running tests for Python repr float text in DeviceMessage and AssetMessage JSON")
	dm, _ := json.Marshal(DeviceMessage{
		DeviceId: 1, ProtocolId: 2,
		Position: map[string]any{"latitude": 19.0, "speed": int64(3), "alt": json.Number("5")},
		Payload:  map[string]any{"v": 1e-05, "list": []any{2.0, map[string]any{"x": 0.0}}},
	})
	wantDM := `{"id":null,"device_id":1,"ident":"","protocol_id":2,"position":{"alt":5,"latitude":19.0,"speed":3},` +
		`"payload":{"list":[2.0,{"x":0.0}],"v":1e-05}}`
	if string(dm) != wantDM {
		t.Errorf("device message:\n got %s\nwant %s", dm, wantDM)
	}

	am, _ := json.Marshal(AssetMessage{
		AssetId:     7,
		Position:    map[string]any{"longitude": -99.0},
		Sensors:     map[string]any{"s": 1e21},
		ReceivedAt:  types.UnixTime{Time: time.UnixMicro(1700000000000000)},
		ElapsedTime: types.Duration(0),
	})
	wantAM := `{"id":null,"asset_id":7,"position":{"longitude":-99.0},"payload":{},"sensors":{"s":1e+21},` +
		`"geofences_ids":[],"distance_traveled":0.0,"received_at":1700000000.0,"elapsed_time":0.0}`
	if string(am) != wantAM {
		t.Errorf("asset message:\n got %s\nwant %s", am, wantAM)
	}

	if _, err := json.Marshal(AssetMessage{DistanceTraveled: math.NaN()}); err == nil {
		t.Error("NaN distance_traveled must fail to marshal")
	}
	if _, err := json.Marshal(DeviceMessage{Payload: map[string]any{"v": math.Inf(1)}}); err == nil {
		t.Error("Inf payload value must fail to marshal")
	}
}
