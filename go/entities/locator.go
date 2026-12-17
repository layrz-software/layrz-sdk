package entities

import (
	"encoding/json"

	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// LocatorMqttConfig is the MQTT connection a locator publishes its updates to.
type LocatorMqttConfig struct {
	// Host is the MQTT host of the locator.
	Host string `json:"host"`
	// Port is the MQTT port of the locator.
	Port int `json:"port"`
	// Username is the optional MQTT username. Serialized as null when nil.
	Username *string `json:"username"`
	// Password is the optional MQTT password. Serialized as null when nil.
	Password *string `json:"password"`
	// Topic is the MQTT topic of the locator.
	Topic string `json:"topic"`
}

// Locator represents the public location link.
//
// The JSON output carries every field, like Python's model_dump(mode="json", by_alias=True):
// mqtt_config, expires_at and customization_id are written as null when unset and the
// assets, geofences and triggers lists as [] when nil.
type Locator struct {
	// Id is the unique identifier of the locator.
	Id types.Uuid `json:"id"`
	// Token is the token string associated with the locator.
	Token string `json:"token"`
	// OwnerId is the unique identifier of the owner of the locator.
	OwnerId int64 `json:"owner_id"`
	// CreatedAt is the timestamp when the locator was created.
	CreatedAt types.UnixTime `json:"created_at"`
	// UpdatedAt is the timestamp when the locator was last updated.
	UpdatedAt types.UnixTime `json:"updated_at"`
	// MqttConfig is the MQTT configuration of the locator. The key is always present: nil is
	// written as null.
	MqttConfig *LocatorMqttConfig `json:"mqtt_config"`
	// Assets is the slice of assets associated with the locator.
	Assets []Asset `json:"assets"`
	// Geofences is the slice of geofences associated with the locator.
	Geofences []Geofence `json:"geofences"`
	// Triggers is the slice of triggers associated with the locator.
	Triggers []Trigger `json:"triggers"`
	// IsExpired indicates whether the locator has expired.
	IsExpired bool `json:"is_expired"`
	// ExpiresAt is the timestamp when the locator will expire. Serialized as null when nil.
	ExpiresAt *types.UnixTime `json:"expires_at"`
	// CustomizationId is the identifier for any customization applied to the locator. Serialized
	// as null when nil.
	CustomizationId *int64 `json:"customization_id"`
}

// MarshalJSON writes every field, turning nil lists into [].
func (l Locator) MarshalJSON() ([]byte, error) {
	type alias Locator
	out := alias(l)
	if out.Assets == nil {
		out.Assets = []Asset{}
	}
	if out.Geofences == nil {
		out.Geofences = []Geofence{}
	}
	if out.Triggers == nil {
		out.Triggers = []Trigger{}
	}
	return json.Marshal(out)
}
