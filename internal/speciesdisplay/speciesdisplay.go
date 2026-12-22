// Package speciesdisplay maps species to the custom display names users set in
// realtime.species.config (conf.SpeciesConfig.DisplayName).
//
// A display name only changes what is shown. A detection's common name, the
// name resolver chain, species config lookups, include/exclude matching and
// consensus rules all keep using the resolved common name, so a config entry
// keyed "european robin" keeps matching even after it is given the display name
// "Robin".
//
// Config keys may be common names (the usual case) or scientific names. Build
// resolves each key with a display name to scientific names once; Lookup is then
// an O(1) map read keyed by the canonical scientific name, so it is safe on hot
// paths. Cache rebuilds the mapping only when the settings snapshot or the name
// source changes, which keeps it hot-reloadable without per-request work.
//
// The package depends only on conf and openfauna so that any layer (the API,
// notifications, MQTT) can use it without an import cycle.
package speciesdisplay

import (
	"maps"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/tphakala/birdnet-go/internal/conf"
	"github.com/tphakala/birdnet-go/internal/openfauna"
)

// CommonResolver resolves a common name, as config keys hold it, to the
// scientific name of the species it names in the running label set. It returns
// ok=false when the name is unknown or ambiguous. A nil CommonResolver is
// allowed; Build then relies on the OpenFauna reverse lookup alone.
type CommonResolver func(commonName string) (scientificName string, ok bool)

// Names is an immutable scientific-name to display-name mapping. The zero value
// is an empty mapping and is ready to use.
type Names struct {
	// byKey maps Key(scientific name) -> display name.
	byKey map[string]string
}

// Key returns the lookup key for a scientific name: its canonical OpenFauna
// form (taxonomic aliases collapsed), lower-cased and trimmed. Two scientific
// names for one taxon share a key.
func Key(scientificName string) string {
	return strings.ToLower(openfauna.CanonicalName(scientificName))
}

// Lookup returns the custom display name for a scientific name, or "" when the
// species has none. Matching is case-insensitive and follows taxonomic aliases.
func (n Names) Lookup(scientificName string) string {
	if len(n.byKey) == 0 || scientificName == "" {
		return ""
	}
	return n.byKey[Key(scientificName)]
}

// Len returns the number of species with a display name.
func (n Names) Len() int {
	return len(n.byKey)
}

// All returns a copy of the mapping, keyed by Key(scientific name).
func (n Names) All() map[string]string {
	return maps.Clone(n.byKey)
}

// Build resolves the display names in a species config map to scientific names.
//
// Each key whose entry has a non-blank DisplayName is resolved, in order, by:
//  1. resolve, the running label set's common-name lookup (when non-nil);
//  2. the OpenFauna reverse lookup for locale, which also finds English names;
//  3. otherwise the key itself, taken as a scientific name.
//
// When two keys resolve to the same species, a key that is itself the scientific
// name wins over a common-name key, and otherwise the alphabetically first key
// wins, so the result does not depend on map iteration order.
func Build(config map[string]conf.SpeciesConfig, resolve CommonResolver, locale string) Names {
	type entry struct {
		key  string
		name string
	}
	entries := make([]entry, 0, len(config))
	for key, cfg := range config {
		name := strings.TrimSpace(cfg.DisplayName)
		key = strings.ToLower(strings.TrimSpace(key))
		if name == "" || key == "" {
			continue
		}
		entries = append(entries, entry{key: key, name: name})
	}
	if len(entries) == 0 {
		return Names{}
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.key, b.key) })

	resolved := make(map[string][]string, len(entries))
	var unresolved []string
	for _, e := range entries {
		if resolve != nil {
			if sci, ok := resolve(e.key); ok && sci != "" {
				resolved[e.key] = []string{sci}
				continue
			}
		}
		unresolved = append(unresolved, e.key)
	}
	if len(unresolved) > 0 {
		// O(dataset) once per rebuild, never per lookup.
		maps.Copy(resolved, openfauna.ReverseResolveToScientificNames(unresolved, locale))
	}

	byKey := make(map[string]string, len(entries))
	fromScientificKey := make(map[string]bool, len(entries))
	for _, e := range entries {
		sciNames, ok := resolved[e.key]
		if !ok || len(sciNames) == 0 {
			// Unknown as a common name: take the key as a scientific name.
			sciNames = []string{e.key}
		}
		for _, sci := range sciNames {
			k := Key(sci)
			isScientificKey := Key(e.key) == k
			if _, taken := byKey[k]; taken && (fromScientificKey[k] || !isScientificKey) {
				continue
			}
			byKey[k] = e.name
			fromScientificKey[k] = isScientificKey
		}
	}
	return Names{byKey: byKey}
}

// cacheEntry is one built mapping together with the inputs it was built from.
type cacheEntry struct {
	settings *conf.Settings
	source   any
	names    Names
}

// Cache holds the most recently built Names and rebuilds it only when the
// settings snapshot or the name source changes. Settings are copy-on-write
// (conf.UpdateSettings publishes a new *conf.Settings), so comparing pointers is
// enough to notice a change. The zero value is ready to use and Cache is safe
// for concurrent use; concurrent rebuilds after a change are harmless, the last
// one stored wins.
type Cache struct {
	current atomic.Pointer[cacheEntry]
}

// Get returns the display names for the given settings snapshot. source
// identifies the name data behind resolve (for example the species-index
// snapshot pointer); pass nil when resolve is nil or never changes. A nil
// settings returns an empty mapping.
func (c *Cache) Get(settings *conf.Settings, source any, resolve CommonResolver) Names {
	if settings == nil {
		return Names{}
	}
	if cur := c.current.Load(); cur != nil && cur.settings == settings && cur.source == source {
		return cur.names
	}
	names := Build(settings.Realtime.Species.Config, resolve, settings.BirdNET.Locale)
	c.current.Store(&cacheEntry{settings: settings, source: source, names: names})
	return names
}

// detectionCache backs ForDetection. It is keyed by settings only (no name
// source), so it is shared by every caller outside the API.
var detectionCache Cache

// ForDetection returns the custom display name for a detected species, or ""
// when it has none. It matches config entries the way species thresholds do: a
// key equal to the detection's common name (case-insensitive) wins, otherwise
// the key is resolved to a scientific name through OpenFauna or taken as one
// (see Build). Use it where no species-name index is at hand, such as
// notifications and MQTT; it reads only the given settings snapshot, so
// settings changes apply to the next call.
func ForDetection(settings *conf.Settings, commonName, scientificName string) string {
	if settings == nil || len(settings.Realtime.Species.Config) == 0 {
		return ""
	}
	if commonName != "" {
		if cfg, ok := settings.Realtime.Species.Config[strings.ToLower(commonName)]; ok {
			if name := strings.TrimSpace(cfg.DisplayName); name != "" {
				return name
			}
		}
	}
	return detectionCache.Get(settings, nil, nil).Lookup(scientificName)
}
