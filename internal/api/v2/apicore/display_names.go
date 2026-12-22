package apicore

import (
	"github.com/tphakala/birdnet-go/internal/speciesdisplay"
	"github.com/tphakala/birdnet-go/internal/speciesindex"
)

// SetNameSnapshotSource injects the accessor for the current species-name index
// snapshot. The facade owns the index and calls this once during construction;
// the accessor is read per call, so a later swap of the underlying index is
// observed. A nil fn clears it.
func (c *Core) SetNameSnapshotSource(fn func() *speciesindex.Snapshot) {
	if fn == nil {
		c.nameSnapshot.Store(nil)
		return
	}
	c.nameSnapshot.Store(&fn)
}

// SpeciesDisplayNames returns the custom species display names
// (realtime.species.config displayName) for the current settings. Config keys
// are resolved to scientific names through the running species-name index, so a
// key matches the same species its threshold applies to. The mapping is rebuilt
// only when the settings snapshot or the index changes, so this is cheap enough
// to call per request.
func (c *Core) SpeciesDisplayNames() speciesdisplay.Names {
	settings := c.CurrentSettings()
	if settings == nil {
		return speciesdisplay.Names{}
	}
	snap := speciesindex.Empty()
	if fn := c.nameSnapshot.Load(); fn != nil {
		if s := (*fn)(); s != nil {
			snap = s
		}
	}
	return c.displayNames.Get(settings, snap, func(common string) (string, bool) {
		sci, ok := snap.CommonToSci[speciesindex.Fold(common)]
		return sci, ok
	})
}

// SpeciesDisplayName returns the custom display name for a scientific name, or
// "" when the species has none. It is the value of the optional displayName
// field next to commonName in API responses; commonName itself is unchanged.
func (c *Core) SpeciesDisplayName(scientificName string) string {
	return c.SpeciesDisplayNames().Lookup(scientificName)
}
