package entities

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/layrz-software/layrz-sdk/go/v4/enums"
)

func TestAssetStaticPositionLeniency(t *testing.T) {
	t.Log("Running tests for Asset static_position leniency")
	for name, sp := range map[string]string{
		"string":       `"{\"latitude\": 1, \"longitude\": 2}"`,
		"list":         `[1, 2]`,
		"invalid dict": `{"latitude": "x"}`,
		"missing lon":  `{"latitude": 1}`,
		"null":         `null`,
		"number":       `5`,
	} {
		var a Asset
		raw := `{"id":1,"name":"a","operation_mode":"STATIC","static_position":` + sp + `}`
		if err := json.Unmarshal([]byte(raw), &a); err != nil {
			t.Errorf("%s: unexpected error %v", name, err)
		}
		if a.StaticPosition != nil {
			t.Errorf("%s: expected nil static position, got %+v", name, a.StaticPosition)
		}
	}

	var a Asset
	raw := `{"id":1,"name":"a","operation_mode":"STATIC","static_position":{"latitude":1.5,"longitude":2,"altitude":3}}`
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		t.Fatal(err)
	}
	if a.StaticPosition == nil || a.StaticPosition.Latitude != 1.5 || *a.StaticPosition.Altitude != 3 {
		t.Errorf("unexpected static position %+v", a.StaticPosition)
	}
}

func TestAssetOperationModeValidation(t *testing.T) {
	t.Log("Running tests for Asset operation_mode validation and device/children clearing")
	for _, bad := range []string{`"static"`, `"WHATEVER"`, `null`} {
		if err := json.Unmarshal([]byte(`{"id":1,"name":"a","operation_mode":`+bad+`}`), &Asset{}); err == nil {
			t.Errorf("operation_mode %s: expected an error", bad)
		}
	}

	var multi Asset
	raw := `{"id":1,"name":"a","operation_mode":"ASSETMULTIPLE","devices":[{"id":1}],"children":[{"id":2}]}`
	if err := json.Unmarshal([]byte(raw), &multi); err != nil {
		t.Fatal(err)
	}
	if len(multi.Devices) != 0 || len(multi.Children) != 1 {
		t.Errorf("ASSETMULTIPLE must drop devices: %d devices, %d children", len(multi.Devices), len(multi.Children))
	}

	var single Asset
	raw = `{"id":1,"name":"a","operation_mode":"SINGLE","devices":[{"id":1}],"children":[{"id":2}]}`
	if err := json.Unmarshal([]byte(raw), &single); err != nil {
		t.Fatal(err)
	}
	if len(single.Devices) != 1 || len(single.Children) != 0 {
		t.Errorf("SINGLE must drop children: %d devices, %d children", len(single.Devices), len(single.Children))
	}
}

func TestAssetOperationModeIsValid(t *testing.T) {
	t.Log("Running tests for AssetOperationMode.IsValid")
	if !enums.AssetOperationModeZone.IsValid() || enums.AssetOperationMode("zone").IsValid() {
		t.Error("IsValid must accept exact known values only")
	}
}

func TestAssetAndDeviceNullDefaults(t *testing.T) {
	t.Log("Running tests for Asset and Device JSON null/empty defaults")
	out, err := json.Marshal(Asset{Id: 1, Name: "a", OperationMode: enums.AssetOperationModeStatic})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":1,"name":"a","vin":null,"plate":null,"kind_id":null,"operation_mode":"STATIC","sensors":[],` +
		`"custom_fields":[],"devices":[],"children":[],"static_position":null,"points":[],"primary_id":null,` +
		`"contacts":[],"owner_id":null,"partition_number":null}`
	if string(out) != want {
		t.Errorf("asset JSON:\n got %s\nwant %s", out, want)
	}

	// authenticated_users / authenticated_assets are omitted when empty and kept when set.
	withAuth, _ := json.Marshal(Asset{AuthenticatedUsers: []User{{ID: 1}}})
	if !strings.Contains(string(withAuth), `"authenticated_users":[`) || strings.Contains(string(withAuth), "authenticated_assets") {
		t.Errorf("authenticated_* omitempty semantics broken: %s", withAuth)
	}

	dev, _ := json.Marshal(Device{Id: 1})
	if !strings.Contains(string(dev), `"protocol_id":null`) || !strings.Contains(string(dev), `"modbus":null`) {
		t.Errorf("device JSON must carry null protocol_id and modbus, got %s", dev)
	}
	if strings.Contains(string(dev), `"model"`) {
		t.Errorf("nil model must stay omitted (Python 4.2.11 has no model), got %s", dev)
	}

	alt, _ := json.Marshal(StaticPosition{Latitude: 1, Longitude: 2})
	if string(alt) != `{"latitude":1.0,"longitude":2.0,"altitude":null}` {
		t.Errorf("static position JSON = %s", alt)
	}
}
