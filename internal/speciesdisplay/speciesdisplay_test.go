package speciesdisplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tphakala/birdnet-go/internal/conf"
)

const testLocale = "en-uk"

// labelResolver is a CommonResolver over a fixed lower-cased common -> scientific map.
func labelResolver(m map[string]string) CommonResolver {
	return func(common string) (string, bool) {
		sci, ok := m[common]
		return sci, ok
	}
}

func TestBuild_CommonNameKeyViaResolver(t *testing.T) {
	t.Parallel()
	cfg := map[string]conf.SpeciesConfig{
		"european robin": {Threshold: 0.5, DisplayName: "Robin"},
	}
	names := Build(cfg, labelResolver(map[string]string{"european robin": "Erithacus rubecula"}), testLocale)

	assert.Equal(t, "Robin", names.Lookup("Erithacus rubecula"))
	assert.Equal(t, "Robin", names.Lookup("erithacus rubecula"), "lookup is case-insensitive")
	assert.Empty(t, names.Lookup("Turdus merula"))
	assert.Equal(t, 1, names.Len())
}

func TestBuild_CommonNameKeyViaOpenFauna(t *testing.T) {
	t.Parallel()
	// No label-set resolver: the OpenFauna reverse lookup resolves the key.
	cfg := map[string]conf.SpeciesConfig{
		"european robin": {DisplayName: "Robin"},
	}
	names := Build(cfg, nil, testLocale)

	assert.Equal(t, "Robin", names.Lookup("Erithacus rubecula"))
}

func TestBuild_ScientificNameKey(t *testing.T) {
	t.Parallel()
	cfg := map[string]conf.SpeciesConfig{
		"turdus merula": {DisplayName: "Blackbird"},
	}
	names := Build(cfg, labelResolver(nil), testLocale)

	assert.Equal(t, "Blackbird", names.Lookup("Turdus merula"))
}

func TestBuild_TaxonomicAlias(t *testing.T) {
	t.Parallel()
	// The key names the legacy BirdNET+ wren; detections may carry either name.
	cfg := map[string]conf.SpeciesConfig{
		"nannus troglodytes": {DisplayName: "Wren"},
	}
	names := Build(cfg, nil, testLocale)

	assert.Equal(t, "Wren", names.Lookup("Nannus troglodytes"))
	assert.Equal(t, "Wren", names.Lookup("Troglodytes troglodytes"))
}

func TestBuild_CommonNameMatchingSeveralAliases(t *testing.T) {
	t.Parallel()
	// OpenFauna maps "Eurasian Wren" to both the legacy and the canonical name.
	cfg := map[string]conf.SpeciesConfig{
		"eurasian wren": {DisplayName: "Wren"},
	}
	names := Build(cfg, nil, testLocale)

	assert.Equal(t, "Wren", names.Lookup("Troglodytes troglodytes"))
	assert.Equal(t, "Wren", names.Lookup("Nannus troglodytes"))
}

func TestBuild_EmptyAndBlankDisplayNamesIgnored(t *testing.T) {
	t.Parallel()
	cfg := map[string]conf.SpeciesConfig{
		"european robin": {Threshold: 0.5},
		"turdus merula":  {DisplayName: "   "},
	}
	names := Build(cfg, nil, testLocale)

	assert.Zero(t, names.Len())
	assert.Empty(t, names.Lookup("Erithacus rubecula"))
	assert.Empty(t, names.Lookup("Turdus merula"))
	assert.Empty(t, names.Lookup(""))
}

func TestBuild_DisplayNameTrimmed(t *testing.T) {
	t.Parallel()
	cfg := map[string]conf.SpeciesConfig{
		"turdus merula": {DisplayName: "  Blackbird  "},
	}
	assert.Equal(t, "Blackbird", Build(cfg, nil, testLocale).Lookup("Turdus merula"))
}

func TestBuild_ScientificKeyWinsOverCommonKey(t *testing.T) {
	t.Parallel()
	cfg := map[string]conf.SpeciesConfig{
		"european robin":     {DisplayName: "From common"},
		"erithacus rubecula": {DisplayName: "From scientific"},
	}
	for range 5 { // map iteration order must not matter
		names := Build(cfg, nil, testLocale)
		require.Equal(t, "From scientific", names.Lookup("Erithacus rubecula"))
	}
}

func TestBuild_NilAndEmptyConfig(t *testing.T) {
	t.Parallel()
	assert.Zero(t, Build(nil, nil, testLocale).Len())
	assert.Zero(t, Build(map[string]conf.SpeciesConfig{}, nil, testLocale).Len())

	var zero Names
	assert.Empty(t, zero.Lookup("Erithacus rubecula"))
	assert.Empty(t, zero.All())
}

func TestNames_AllIsACopy(t *testing.T) {
	t.Parallel()
	names := Build(map[string]conf.SpeciesConfig{"turdus merula": {DisplayName: "Blackbird"}}, nil, testLocale)
	all := names.All()
	assert.Equal(t, map[string]string{"turdus merula": "Blackbird"}, all)

	all["turdus merula"] = "changed"
	assert.Equal(t, "Blackbird", names.Lookup("Turdus merula"))
}

func TestCache_RebuildsOnlyWhenInputsChange(t *testing.T) {
	t.Parallel()
	calls := 0
	resolve := func(common string) (string, bool) {
		calls++
		return map[string]string{"european robin": "Erithacus rubecula"}[common], common == "european robin"
	}
	settings := &conf.Settings{}
	settings.BirdNET.Locale = testLocale
	settings.Realtime.Species.Config = map[string]conf.SpeciesConfig{
		"european robin": {DisplayName: "Robin"},
	}
	source := new(int)

	var cache Cache
	assert.Equal(t, "Robin", cache.Get(settings, source, resolve).Lookup("Erithacus rubecula"))
	assert.Equal(t, "Robin", cache.Get(settings, source, resolve).Lookup("Erithacus rubecula"))
	assert.Equal(t, 1, calls, "unchanged inputs reuse the built mapping")

	// A new settings snapshot (copy-on-write update) triggers a rebuild.
	updated := &conf.Settings{}
	updated.BirdNET.Locale = testLocale
	updated.Realtime.Species.Config = map[string]conf.SpeciesConfig{
		"european robin": {DisplayName: "Robin redbreast"},
	}
	assert.Equal(t, "Robin redbreast", cache.Get(updated, source, resolve).Lookup("Erithacus rubecula"))
	assert.Equal(t, 2, calls)

	// A new name source triggers a rebuild too.
	cache.Get(updated, new(int), resolve)
	assert.Equal(t, 3, calls)

	assert.Zero(t, cache.Get(nil, source, resolve).Len())
}

func TestForDetection(t *testing.T) {
	t.Parallel()
	settings := &conf.Settings{}
	settings.BirdNET.Locale = testLocale
	settings.Realtime.Species.Config = map[string]conf.SpeciesConfig{
		// Keyed by a common name OpenFauna does not know: only the detection's
		// own common name can match it, the same way its threshold applies.
		"robin redbreast": {Threshold: 0.5, DisplayName: "Robin"},
		"turdus merula":   {DisplayName: "Blackbird"},
		"great tit":       {Threshold: 0.7},
	}

	assert.Equal(t, "Robin", ForDetection(settings, "Robin Redbreast", "Erithacus rubecula"))
	assert.Equal(t, "Blackbird", ForDetection(settings, "Eurasian Blackbird", "Turdus merula"))
	assert.Empty(t, ForDetection(settings, "Great Tit", "Parus major"))
	assert.Empty(t, ForDetection(nil, "Robin Redbreast", "Erithacus rubecula"))
	assert.Empty(t, ForDetection(&conf.Settings{}, "Robin Redbreast", "Erithacus rubecula"))
}
