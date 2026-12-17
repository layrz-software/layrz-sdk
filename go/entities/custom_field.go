package entities

// CustomField represents a custom field entity.
type CustomField struct {
	// Id is the optional identifier of the custom field, null when it has not been stored.
	Id *int64 `json:"id"`
	// Name of the custom field.
	Name string `json:"name"`
	// Value of the custom field.
	Value string `json:"value"`
	// Indicates whether the custom field is fixed and cannot be modified.
	IsFixed bool `json:"is_fixed"`
}
