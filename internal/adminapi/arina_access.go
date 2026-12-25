package adminapi

import (
	"net/http"

	"github.com/bropines/rdpanel/internal/httpx"
)

func (c *b2bCore) handleArinaAccess(w http.ResponseWriter, r *http.Request) {
	rows, err := c.d.Store.ArinaRatings.Grants(r.Context(), 200)
	if err != nil {
		c.fail(w, r, "access grants", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}
