package entities

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

func TestLocatorMarshalCarriesEveryKey(t *testing.T) {
	t.Log("Running tests for Locator JSON keys: updated_at, mqtt_config null, empty lists")
	out, err := json.Marshal(Locator{
		Id:        types.Uuid(uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
		Token:     "tok",
		OwnerId:   1,
		CreatedAt: types.UnixTime{Time: time.UnixMicro(1770465935000000)},
		UpdatedAt: types.UnixTime{Time: time.UnixMicro(1770465999500000)},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"550e8400-e29b-41d4-a716-446655440000","token":"tok","owner_id":1,"created_at":1770465935.0,` +
		`"updated_at":1770465999.5,"mqtt_config":null,"assets":[],"geofences":[],"triggers":[],"is_expired":false,` +
		`"expires_at":null,"customization_id":null}`
	if string(out) != want {
		t.Errorf("locator JSON:\n got %s\nwant %s", out, want)
	}
}

func TestLocatorMqttConfigRoundTrip(t *testing.T) {
	t.Log("Running tests for LocatorMqttConfig")
	data := `{"id":"550e8400-e29b-41d4-a716-446655440000","token":"t","owner_id":1,"created_at":1,"updated_at":2,` +
		`"mqtt_config":{"host":"h","port":8883,"topic":"x"}}`
	var locator Locator
	if err := json.Unmarshal([]byte(data), &locator); err != nil {
		t.Fatal(err)
	}
	if locator.MqttConfig == nil || locator.MqttConfig.Host != "h" || locator.MqttConfig.Port != 8883 {
		t.Fatalf("unexpected mqtt config: %+v", locator.MqttConfig)
	}
	out, _ := json.Marshal(locator.MqttConfig)
	if string(out) != `{"host":"h","port":8883,"username":null,"password":null,"topic":"x"}` {
		t.Errorf("mqtt config JSON = %s", out)
	}
}

func TestTriggerMarshalDefaults(t *testing.T) {
	t.Log("Running tests for Trigger JSON keys and Python quirks")
	zero := types.Duration(0)
	out, err := json.Marshal(Trigger{Id: 1, Name: "n", Code: "c", WhenCaseExpiresDelta: &zero, HasCaseExpiry: true})
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	for _, fragment := range []string{
		`"type":null`, `"has_case_expirity":true`, `"sequence":0`, `"is_plain_crontab":false`,
		`"when_case_expires_delta":null`, `"weekdays":[]`, `"manual_action_fields":[]`, `"cooldown_time":0.0`,
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("trigger JSON misses %s: %s", fragment, text)
		}
	}
	if strings.Contains(text, "has_case_expiry") {
		t.Errorf("trigger JSON still carries has_case_expiry: %s", text)
	}
}

func TestTriggerUnmarshalDefaults(t *testing.T) {
	t.Log("Running tests for Trigger decoding defaults")
	var trigger Trigger
	if err := json.Unmarshal([]byte(`{"id":1,"name":"n","code":"c","priority":"7","manual_action_fields":"x"}`), &trigger); err != nil {
		t.Fatal(err)
	}
	if trigger.Color == nil || *trigger.Color != DefaultTriggerColor {
		t.Errorf("missing color must default to %s, got %v", DefaultTriggerColor, trigger.Color)
	}
	if trigger.Priority != 7 {
		t.Errorf("priority string must convert, got %d", trigger.Priority)
	}
	if trigger.ManualActionFields == nil || len(trigger.ManualActionFields) != 0 {
		t.Errorf("non-list manual_action_fields must become empty, got %v", trigger.ManualActionFields)
	}
	if err := json.Unmarshal([]byte(`{"id":1,"name":"n","code":"c","color":null}`), &trigger); err != nil {
		t.Fatal(err)
	}
	if trigger.Color != nil {
		t.Errorf("explicit null color must stay nil, got %v", *trigger.Color)
	}
}

func TestAssetConstantsDefaults(t *testing.T) {
	t.Log("Running tests for AssetConstants")
	out, err := json.Marshal(AssetConstants{})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"distance_traveled":0.0,"primary_device":"N/A","elapsed_time":0.0}` {
		t.Errorf("asset constants JSON = %s", out)
	}
	var constants AssetConstants
	if err := json.Unmarshal([]byte(`{}`), &constants); err != nil {
		t.Fatal(err)
	}
	if constants.PrimaryDevice != "N/A" {
		t.Errorf("default primary device = %q", constants.PrimaryDevice)
	}
}
