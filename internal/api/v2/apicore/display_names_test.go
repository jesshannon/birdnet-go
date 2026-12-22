package apicore

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tphakala/birdnet-go/internal/conf"
	"github.com/tphakala/birdnet-go/internal/datastore"
	"github.com/tphakala/birdnet-go/internal/imageprovider"
	"github.com/tphakala/birdnet-go/internal/speciesindex"
)

// publishDisplayNameSettings publishes settings carrying the given species config
// to the process-global snapshot CurrentSettings reads, restoring the previous one
// on cleanup. Tests calling it must not run in parallel.
func publishDisplayNameSettings(t *testing.T, config map[string]conf.SpeciesConfig) *conf.Settings {
	t.Helper()
	orig := conf.GetSettings()
	t.Cleanup(func() { conf.StoreSettings(orig) })
	s := &conf.Settings{}
	s.BirdNET.Locale = "en-uk"
	s.Realtime.Species.Config = config
	conf.StoreSettings(s)
	return s
}

func TestCore_SpeciesDisplayName(t *testing.T) {
	// Not parallel: mutates the global conf singleton via conf.StoreSettings.
	publishDisplayNameSettings(t, map[string]conf.SpeciesConfig{
		// A key the label set names differently from OpenFauna, so only the
		// injected index can resolve it.
		"robin redbreast": {DisplayName: "Robin"},
	})

	c := &Core{}
	assert.Empty(t, c.SpeciesDisplayName("Erithacus rubecula"), "no index yet: the key is unknown")

	snap := speciesindex.Build([]string{"Erithacus rubecula_Robin Redbreast"}, nil, "en-uk")
	c.SetNameSnapshotSource(func() *speciesindex.Snapshot { return snap })
	assert.Equal(t, "Robin", c.SpeciesDisplayName("Erithacus rubecula"), "a new index rebuilds the mapping")

	// A settings change is picked up without any other signal (hot reload).
	publishDisplayNameSettings(t, map[string]conf.SpeciesConfig{
		"robin redbreast": {DisplayName: "Robin redbreast"},
	})
	assert.Equal(t, "Robin redbreast", c.SpeciesDisplayName("Erithacus rubecula"))

	c.SetNameSnapshotSource(nil)
	assert.Empty(t, c.SpeciesDisplayName("Erithacus rubecula"))
}

func TestCore_BroadcastDetection_CarriesDisplayName(t *testing.T) {
	// Not parallel: mutates the global conf singleton via conf.StoreSettings.
	publishDisplayNameSettings(t, map[string]conf.SpeciesConfig{
		"european robin": {Threshold: 0.5, DisplayName: "Robin"},
	})

	c := &Core{SSEManager: NewSSEManager()}
	client := newTestSSEClient("client-det", StreamTypeDetections)
	require.True(t, c.SSEManager.AddClient(client))

	note := &datastore.Note{ScientificName: "Erithacus rubecula", CommonName: "European Robin"}
	require.NoError(t, c.BroadcastDetection(note, &imageprovider.BirdImage{}))

	got := <-client.Channel
	assert.Equal(t, "European Robin", got.CommonName, "commonName is unchanged")
	assert.Equal(t, "Robin", got.DisplayName)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"displayName":"Robin"`)
}
