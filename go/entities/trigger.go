package entities

import (
	"github.com/layrz-software/layrz-sdk/go/v4/enums"
	"github.com/layrz-software/layrz-sdk/go/v4/types"
)

// DefaultTriggerColor is the color Python assigns to a trigger that carries no color key.
const DefaultTriggerColor = "#2196F3"

// Trigger is the event or condition that causes a broadcast to be sent.
//
// The JSON output carries every field, like Python's model_dump(mode="json", by_alias=True): nil
// slices are written as [], nil pointers as null, an empty Type as null, and a zero duration on
// when_case_expires_delta, search_time_delta and locator_expires_delta as null (Python writes
// None for a falsy timedelta there). See trigger_json.go.
type Trigger struct {
	// Id is the unique identifier of the trigger.
	Id int64 `json:"id"`
	// Name is the name of the trigger.
	Name string `json:"name"`
	// Code is the code associated with the trigger.
	Code string `json:"code"`
	// CooldownTime is the cooldown time in seconds before the trigger can be activated again.
	CooldownTime types.Duration `json:"cooldown_time"`
	// Type is the type of the trigger. An empty value is written as null.
	Type enums.TriggerKind `json:"type"`
	// PresenceType is the presence type for presence-in-geofence triggers.
	PresenceType *enums.TriggerPresenceType `json:"presence_type"`
	// CaseType is the case type for case-related triggers.
	CaseType *enums.TriggerCaseKind `json:"case_type"`
	// CaseCommentPattern is the comment pattern for comment-related triggers.
	CaseCommentPattern *enums.TriggerCommentPattern `json:"case_comment_pattern"`
	// CaseCommentValue is the comment value for comment-related triggers.
	CaseCommentValue *string `json:"case_comment_value"`
	// ExactHour is the exact hour for exact-time triggers.
	ExactHour *types.Time `json:"exact_hour"`
	// CrontabFormat is the crontab format for scheduling triggers.
	CrontabFormat *string `json:"crontab_format"`
	// Weekdays is the list of weekdays for scheduling triggers.
	Weekdays []enums.Weekday `json:"weekdays"`
	// IsPlainCrontab indicates if the crontab is plain (without seconds). Always serialized.
	IsPlainCrontab bool `json:"is_plain_crontab"`
	// TimezoneId is the timezone identifier for scheduling triggers.
	TimezoneId *int64 `json:"timezone_id"`
	// Parameters is the list of parameters for the trigger.
	Parameters []string `json:"parameters"`
	// ManualActionFields is the list of manual action fields for manual action triggers.
	ManualActionFields []map[string]any `json:"manual_action_fields"`
	// Formula is the formula for formula-based triggers.
	Formula *string `json:"formula"`
	// Script is the script for python script triggers.
	Script *string `json:"script"`
	// IsLegacy indicates if the trigger is a legacy trigger.
	IsLegacy bool `json:"is_legacy"`
	// Priority is the priority of the trigger.
	Priority int `json:"priority"`
	// Color is the color associated with the trigger.
	Color *string `json:"color"`
	// Sequence is the sequence number of the trigger. Always serialized, 0 by default.
	Sequence int `json:"sequence"`
	// CareProtocolId is the care protocol identifier associated with the trigger.
	CareProtocolId *int64 `json:"care_protocol_id"`
	// HasCaseExpiry indicates (JSON key has_case_expirity, as in Python) if the trigger has case expiry.
	HasCaseExpiry bool `json:"has_case_expirity"`
	// WhenCaseExpiresDelta is the duration after which the case expires.
	WhenCaseExpiresDelta *types.Duration `json:"when_case_expires_delta"`
	// ShouldStack indicates if the trigger should stack.
	ShouldStack bool `json:"should_stack"`
	// StackUpperLimit is the upper limit for stacking.
	StackUpperLimit *int `json:"stack_upper_limit"`
	// OwnerId is the identifier of the owner of the trigger.
	OwnerId *int64 `json:"owner_id"`
	// SearchTimeDelta is the search time duration for the trigger.
	SearchTimeDelta *types.Duration `json:"search_time_delta"`
	// IsPaused indicates if the trigger is paused.
	IsPaused bool `json:"is_paused"`
	// ShouldGenerateLocator indicates if the trigger should generate a locator.
	ShouldGenerateLocator bool `json:"should_generate_locator"`
	// LocatorExpiresDelta is the duration after which the locator expires.
	LocatorExpiresDelta *types.Duration `json:"locator_expires_delta"`
	// LocatorExpiresTriggersIds is the list of trigger IDs that cause the locator to expire.
	LocatorExpiresTriggersIds []int64 `json:"locator_expires_triggers_ids"`
	// LocatorGeofencesIds is the list of geofence IDs associated with the locator.
	LocatorGeofencesIds []int64 `json:"locator_geofences_ids"`
	// LocatorCustomizationId is the customization ID for the locator.
	LocatorCustomizationId *int64 `json:"locator_customization_id"`
}
