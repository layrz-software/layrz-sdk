package entities

import "github.com/layrz-software/layrz-sdk/go/v4/enums"

// Asset represents an asset entity.
//
// The JSON output carries every field, in the same order as the Python SDK: nil slices serialize
// as [] and nil pointers as null. The two exceptions are authenticated_users and
// authenticated_assets, which Python 4.2.11 does not have: they are omitted when empty.
type Asset struct {
	// Id is the unique identifier of the asset.
	Id int64 `json:"id"`
	// Name of the asset
	Name string `json:"name"`
	// Optional Vehicle Identification Number or any other unique identifier
	VIN *string `json:"vin"`
	// Optional License plate number of the asset, or any other secondary identifier
	Plate *string `json:"plate"`
	// Optional KindId representing the type or category of the asset
	KindId *int64 `json:"kind_id"`
	// OperationMode indicates the current operation mode of the asset
	OperationMode enums.AssetOperationMode `json:"operation_mode"`
	// Sensors associated with the asset
	Sensors []Sensor `json:"sensors"`
	// CustomFields holds additional custom data for the asset
	CustomFields []CustomField `json:"custom_fields"`
	// Devices associated with the asset, only populated on Operation Mode is not ASSETMULTIPLE
	Devices []Device `json:"devices"`
	// Children assets, only populated when Operation Mode is ASSETMULTIPLE
	Children []Asset `json:"children"`
	// StaticPosition is the fixed position of the asset when in STATIC mode
	StaticPosition *StaticPosition `json:"static_position"`
	// Points of the static zone polygon when in ZONE mode
	Points []StaticPosition `json:"points"`
	// PrimaryId is the identifier of the primary device linked to the asset
	PrimaryId *int64 `json:"primary_id"`
	// Contacts associated with the asset
	Contacts []AssetContact `json:"contacts"`
	// OwnerId is the identifier of the user who owns the asset
	OwnerId *int64 `json:"owner_id"`
	// PartitionNumber is the partition number the asset belongs to, useful on multi-tenant systems
	PartitionNumber *int64 `json:"partition_number"`
	// AuthenticatedUsers is the list of users authenticated to operate this asset
	AuthenticatedUsers []User `json:"authenticated_users,omitempty"`
	// AuthenticatedAssets is the list of assets authenticated to interact with this asset
	AuthenticatedAssets []AuthenticatedAsset `json:"authenticated_assets,omitempty"`
}

// Primary returns the primary device associated with the asset, matching the Python SDK property.
//
// It returns nil unless the operation mode is SINGLE or MULTIPLE. Otherwise it returns a pointer to
// the first device in Devices whose IsPrimary is true, or nil when there is none. A nil receiver
// returns nil. The pointer aliases the Devices slice element, it is not a copy.
func (a *Asset) Primary() *Device {
	if a == nil {
		return nil
	}

	if a.OperationMode != enums.AssetOperationModeSingle && a.OperationMode != enums.AssetOperationModeMultiple {
		return nil
	}

	for i := range a.Devices {
		if a.Devices[i].IsPrimary {
			return &a.Devices[i]
		}
	}

	return nil
}

// AssetType returns the KindId of the asset, it's an alias for better readability
func (a *Asset) AssetType() *int64 {
	return a.KindId
}
