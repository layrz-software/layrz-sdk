package entities

import "github.com/layrz-software/layrz-sdk/go/v4/types"

// Function represents a function entity.
//
// MaximumTime and MinutesDelta are durations serialized as float seconds, like the Python timedelta
// fields of the SDK. Nil pointers serialize as null, matching Python.
type Function struct {
	// ID is the primary key of the function.
	ID int64 `json:"id"`
	// Name is the name of the function.
	Name string `json:"name"`
	// MaximumTime is the maximum time for the function to run.
	MaximumTime *types.Duration `json:"maximum_time"`
	// MinutesDelta is the time delta for the function to run.
	MinutesDelta *types.Duration `json:"minutes_delta"`
	// ExternalIdentifiers is the list of external identifiers of the function.
	ExternalIdentifiers []string `json:"external_identifiers"`
	// Credentials holds the credentials of the function.
	Credentials map[string]any `json:"credentials"`
	// Assets is the list of assets associated with the function.
	Assets []Asset `json:"assets"`
	// OwnerID is the identifier of the owner of the function.
	OwnerID *int64 `json:"owner_id"`
	// AlgorithmID is the identifier of the algorithm of the function.
	AlgorithmID int64 `json:"algorithm_id"`
}
