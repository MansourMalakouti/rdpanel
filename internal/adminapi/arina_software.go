package adminapi

import (
	"net/http"

	"github.com/bropines/rdpanel/internal/httpx"
)

func (c *b2bCore) handleArinaSoftware(w http.ResponseWriter, r *http.Request) {
	devices, err := c.d.Store.ArinaRatings.Software(r.Context())
	if err != nil {
		c.fail(w, r, "software", err)
		return
	}
	changes, err := c.d.Store.ArinaRatings.SoftwareChanges(r.Context(), 500)
	if err != nil {
		c.fail(w, r, "software changes", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": devices, "changes": changes})
}
