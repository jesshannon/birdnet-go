package detections

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tphakala/birdnet-go/internal/api/v2/apicore"
	"github.com/tphakala/birdnet-go/internal/api/v2/apitest"
	"github.com/tphakala/birdnet-go/internal/conf"
	"github.com/tphakala/birdnet-go/internal/detection"
)

// TestResultToDetectionResponse_DisplayName pins the optional displayName field:
// set from realtime.species.config next to an unchanged commonName, omitted for a
// species without one.
func TestResultToDetectionResponse_DisplayName(t *testing.T) {
	_, _, h := setupTestEnvironment(t, apitest.WithSettingsFunc(func(s *conf.Settings) {
		s.BirdNET.Locale = "en-uk"
		s.Realtime.Species.Config = map[string]conf.SpeciesConfig{
			"european robin": {Threshold: 0.5, DisplayName: "Robin"},
		}
	}))

	robin := &detection.Result{}
	robin.Species.ScientificName = "Erithacus rubecula"
	robin.Species.CommonName = "European Robin"
	resp := h.resultToDetectionResponse(robin, false, nil)
	assert.Equal(t, "European Robin", resp.CommonName)
	assert.Equal(t, "Robin", resp.DisplayName)

	body, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"displayName":"Robin"`)

	tit := &detection.Result{}
	tit.Species.ScientificName = "Parus major"
	tit.Species.CommonName = "Great Tit"
	resp = h.resultToDetectionResponse(tit, false, nil)
	assert.Empty(t, resp.DisplayName)
	body, err = json.Marshal(resp)
	require.NoError(t, err)
	assert.NotContains(t, string(body), "displayName")
}

// TestResolveCommonNameSubstrings_MatchesDisplayNames pins that the server-side
// species search also matches custom display names, mapping them back to the
// species' scientific name.
func TestResolveCommonNameSubstrings_MatchesDisplayNames(t *testing.T) {
	_, _, h := setupTestEnvironment(t, apitest.WithSettingsFunc(func(s *conf.Settings) {
		s.BirdNET.Locale = "en-uk"
		s.Realtime.Species.Config = map[string]conf.SpeciesConfig{
			"european robin": {Threshold: 0.5, DisplayName: "Garden Robin"},
		}
	}))
	h.loadFoldedCommonNameMap = func() map[string]string {
		return map[string]string{
			"Erithacus rubecula": apicore.NormalizeForLookup("European Robin"),
			"Parus major":        apicore.NormalizeForLookup("Great Tit"),
		}
	}

	assert.Equal(t, []string{"Erithacus rubecula"}, h.resolveCommonNameSubstrings("garden"))
	assert.Equal(t, []string{"Erithacus rubecula"}, h.resolveCommonNameSubstrings("European"),
		"the common name still matches")
	assert.Nil(t, h.resolveCommonNameSubstrings("blue tit"))
}
