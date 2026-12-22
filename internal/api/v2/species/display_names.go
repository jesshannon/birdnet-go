package species

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// speciesDisplayNamesRoute is the path of GetSpeciesDisplayNames.
const speciesDisplayNamesRoute = "/species/display-names"

// GetSpeciesDisplayNames handles GET /api/v2/species/display-names. It returns
// the custom species display names from realtime.species.config as a JSON object
// keyed by lower-cased scientific name. Each species is listed under its
// canonical scientific name and under every scientific name a loaded model
// labels it with (taxonomic aliases), so a client can look a name up by
// lower-casing it without knowing the alias map. It returns {} when no display
// names are set. The common names in other responses are unchanged.
func (c *Handler) GetSpeciesDisplayNames(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK, c.buildDisplayNameIndex())
}

// buildDisplayNameIndex returns the GetSpeciesDisplayNames payload.
func (c *Handler) buildDisplayNameIndex() map[string]string {
	names := c.SpeciesDisplayNames()
	out := names.All()
	if out == nil {
		out = make(map[string]string)
	}
	if len(out) == 0 || c.speciesSnapshot == nil {
		return out
	}
	snap := c.speciesSnapshot()
	if snap == nil {
		return out
	}
	for sci := range snap.LabelBySci {
		if name := names.Lookup(sci); name != "" {
			out[strings.ToLower(sci)] = name
		}
	}
	return out
}
