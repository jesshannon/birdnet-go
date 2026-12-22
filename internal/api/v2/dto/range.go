package dto

// RangeFilterSpecies represents a single species in the range filter. It lives in
// the shared dto package because it is the response element type for two domains:
// the range filter endpoints (/api/v2/range/species/*) and the species picker
// (/api/v2/species/all). Keeping it here avoids a domain-to-domain import between
// those packages. The json tags are the wire contract and must not change.
type RangeFilterSpecies struct {
	Label               string   `json:"label"`
	ScientificName      string   `json:"scientificName"`
	CommonName          string   `json:"commonName"`
	DisplayName         string   `json:"displayName,omitempty"` // User's custom species name (realtime.species.config); commonName is unchanged
	Score               *float64 `json:"score,omitempty"`       // Nullable - only present when individual scores are available
	RangeScore          *float64 `json:"rangeScore,omitempty"`  // Native geomodel score when Score is a synthetic override sentinel
	IsSyntheticOverride bool     `json:"-"`                     // Internal display-dedup provenance; never serialized
	// HasCustomConfig and IsManuallyIncluded report why a species is in the list:
	// it is keyed in realtime.species.config, and/or listed in
	// realtime.species.include. Both are absent-or-true, never explicitly false:
	// the server resolves the user's key (which may be an alias) to a canonical
	// model label, so the client cannot recover this by matching the displayed
	// names against the settings, but a client that gets no field at all must
	// still be able to fall back to that matching rather than read the absence as
	// a definitive "no".
	HasCustomConfig    *bool `json:"hasCustomConfig,omitempty"`
	IsManuallyIncluded *bool `json:"isManuallyIncluded,omitempty"`
}

// FillDisplayNames sets each entry's DisplayName from lookup, which maps a
// scientific name to the user's custom display name ("" for none). It writes
// the slice elements in place.
func FillDisplayNames(species []RangeFilterSpecies, lookup func(scientificName string) string) {
	for i := range species {
		species[i].DisplayName = lookup(species[i].ScientificName)
	}
}
