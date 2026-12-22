package conf

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestSpeciesConfigDisplayName_Persistence(t *testing.T) {
	t.Parallel()
	cfg := SpeciesConfig{Threshold: 0.5, DisplayName: "Robin"}

	yamlData, err := yaml.Marshal(cfg)
	require.NoError(t, err)
	assert.Contains(t, string(yamlData), "displayname: Robin")
	var fromYAML SpeciesConfig
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	assert.Equal(t, "Robin", fromYAML.DisplayName)

	jsonData, err := json.Marshal(cfg)
	require.NoError(t, err)
	assert.Contains(t, string(jsonData), `"displayName":"Robin"`)
	var fromJSON SpeciesConfig
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	assert.Equal(t, "Robin", fromJSON.DisplayName)
}

func TestSpeciesConfigDisplayName_OmittedWhenEmpty(t *testing.T) {
	t.Parallel()
	cfg := SpeciesConfig{Threshold: 0.5}

	yamlData, err := yaml.Marshal(cfg)
	require.NoError(t, err)
	assert.NotContains(t, string(yamlData), "displayname")

	jsonData, err := json.Marshal(cfg)
	require.NoError(t, err)
	assert.NotContains(t, string(jsonData), "displayName")
}

func TestNormalizeSpeciesConfigKeys_TrimsDisplayName(t *testing.T) {
	t.Parallel()
	got := NormalizeSpeciesConfigKeys(map[string]SpeciesConfig{
		"european robin": {Threshold: 0.5, DisplayName: "  Robin  "},
		"Turdus Merula":  {DisplayName: "\tBlackbird\n"},
	})

	assert.Equal(t, "Robin", got["european robin"].DisplayName)
	assert.Equal(t, "Blackbird", got["turdus merula"].DisplayName)
	assert.InDelta(t, 0.5, got["european robin"].Threshold, 1e-9, "other fields are kept")
}

func TestValidateSpeciesConfig_DisplayNameLength(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		display string
		wantErr bool
	}{
		{name: "empty", display: "", wantErr: false},
		{name: "at limit", display: strings.Repeat("a", MaxSpeciesDisplayNameLength), wantErr: false},
		{name: "at limit in multibyte characters", display: strings.Repeat("ö", MaxSpeciesDisplayNameLength), wantErr: false},
		{name: "surrounding space not counted", display: "  " + strings.Repeat("a", MaxSpeciesDisplayNameLength) + "  ", wantErr: false},
		{name: "over limit", display: strings.Repeat("a", MaxSpeciesDisplayNameLength+1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateSpeciesConfigSettings(&SpeciesSettings{
				Config: map[string]SpeciesConfig{"european robin": {Threshold: 0.5, DisplayName: tt.display}},
			})
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "display name")
				return
			}
			require.NoError(t, err)
		})
	}
}
