package species

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tphakala/birdnet-go/internal/api/v2/apitest"
	"github.com/tphakala/birdnet-go/internal/conf"
	"github.com/tphakala/birdnet-go/internal/speciesindex"
)

// displayNameLabels is a small label set: a robin keyed in config by common name,
// a blackbird keyed by scientific name, the wren under its legacy BirdNET+ name
// (alias of Troglodytes troglodytes), and a species with no display name.
var displayNameLabels = []string{
	"Erithacus rubecula_European Robin",
	"Turdus merula_Eurasian Blackbird",
	"Nannus troglodytes_Eurasian Wren",
	"Parus major_Great Tit",
}

// newDisplayNameHandler builds a species handler whose settings carry the given
// species config and whose name index is built from displayNameLabels.
func newDisplayNameHandler(t *testing.T, config map[string]conf.SpeciesConfig) (*Handler, *speciesindex.Snapshot) {
	t.Helper()
	snap := speciesindex.Build(displayNameLabels, nil, "en-uk")
	core := apitest.NewCore(t, apitest.WithSettingsFunc(func(s *conf.Settings) {
		s.BirdNET.Locale = "en-uk"
		s.Realtime.Species.Config = config
	}))
	source := func() *speciesindex.Snapshot { return snap }
	core.SetNameSnapshotSource(source)
	return New(core, source, nil), snap
}

func getDisplayNames(t *testing.T, h *Handler) map[string]string {
	t.Helper()
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v2"+speciesDisplayNamesRoute, http.NoBody)
	rec := httptest.NewRecorder()
	require.NoError(t, h.GetSpeciesDisplayNames(e.NewContext(req, rec)))
	require.Equal(t, http.StatusOK, rec.Code)

	var got map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	return got
}

func TestGetSpeciesDisplayNames(t *testing.T) {
	h, _ := newDisplayNameHandler(t, map[string]conf.SpeciesConfig{
		"european robin":          {Threshold: 0.5, DisplayName: "Robin"},
		"turdus merula":           {DisplayName: "Blackbird"},
		"troglodytes troglodytes": {DisplayName: "Wren"},
		"great tit":               {Threshold: 0.7},
	})

	got := getDisplayNames(t, h)
	assert.Equal(t, "Robin", got["erithacus rubecula"])
	assert.Equal(t, "Blackbird", got["turdus merula"])
	// The wren is listed under the canonical key and the label's legacy name.
	assert.Equal(t, "Wren", got["troglodytes troglodytes"])
	assert.Equal(t, "Wren", got["nannus troglodytes"])
	assert.NotContains(t, got, "parus major", "a config entry without a display name is not listed")
	assert.Len(t, got, 4)

	// The core accessor that fills displayName in other responses agrees.
	assert.Equal(t, "Robin", h.SpeciesDisplayName("Erithacus rubecula"))
	assert.Equal(t, "Wren", h.SpeciesDisplayName("Nannus troglodytes"))
	assert.Empty(t, h.SpeciesDisplayName("Parus major"))
}

func TestGetSpeciesDisplayNames_EmptyObjectWhenNoneSet(t *testing.T) {
	h, _ := newDisplayNameHandler(t, map[string]conf.SpeciesConfig{
		"european robin": {Threshold: 0.5},
	})

	got := getDisplayNames(t, h)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestGetSpeciesInfo_CarriesDisplayName(t *testing.T) {
	h, _ := newDisplayNameHandler(t, map[string]conf.SpeciesConfig{
		"european robin": {DisplayName: "Robin"},
	})

	h.speciesBackendOverride = &stubBackend{rc: rarityContexts(displayNameLabels)[rarityInactive]}

	info, err := h.getSpeciesInfo(t.Context(), "Erithacus rubecula")
	require.NoError(t, err)
	assert.Equal(t, "Robin", info.DisplayName)
	assert.NotEqual(t, "Robin", info.CommonName, "the common name is unchanged")

	raw, err := json.Marshal(info)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"display_name":"Robin"`)
}

func TestGetAllSpecies_CarriesDisplayName(t *testing.T) {
	h, _ := newDisplayNameHandler(t, map[string]conf.SpeciesConfig{
		"european robin": {DisplayName: "Robin"},
	})

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v2/species/all", http.NoBody)
	rec := httptest.NewRecorder()
	require.NoError(t, h.GetAllSpecies(e.NewContext(req, rec)))
	require.Equal(t, http.StatusOK, rec.Code)

	var resp AllSpeciesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	byName := make(map[string]string, len(resp.Species))
	for _, sp := range resp.Species {
		byName[sp.ScientificName] = sp.DisplayName
	}
	assert.Equal(t, "Robin", byName["Erithacus rubecula"])
	assert.Empty(t, byName["Parus major"])
}
