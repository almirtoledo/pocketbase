package core

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

const defaultCollectionCacheTTL = 60 // seconds

var _ optionsValidator = (*collectionBaseOptions)(nil)

type collectionBaseOptions struct {
	Cache CollectionCacheOptions `form:"cache" json:"cache"`
}

// CollectionCacheOptions defines the cache configuration shared by all collection types.
type CollectionCacheOptions struct {
	Enabled bool `form:"enabled" json:"enabled"`
	TTL     int  `form:"ttl" json:"ttl"` // in seconds
}

func (o *collectionBaseOptions) validate(cv *collectionValidator) error {
	return validation.ValidateStruct(o,
		validation.Field(&o.Cache),
	)
}

// Validate makes CollectionCacheOptions validatable by implementing the validation.Validatable interface.
func (o CollectionCacheOptions) Validate() error {
	return validation.ValidateStruct(&o,
		validation.Field(
			&o.TTL,
			validation.When(o.Enabled, validation.Required, validation.Min(1), validation.Max(604800)), // up to 7 days
		),
	)
}

func (m *Collection) setDefaultBaseOptions() {
	if m.collectionBaseOptions.Cache.TTL <= 0 {
		m.collectionBaseOptions.Cache.TTL = defaultCollectionCacheTTL
	}
}

func (m *Collection) normalizeBaseOptions() {
	m.setDefaultBaseOptions()
}
