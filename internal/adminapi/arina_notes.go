package adminapi

import (
	"net/http"

	"github.com/bropines/rdpanel/internal/httpx"
)

func (c *b2bCore) handleArinaNotes(w http.ResponseWriter, r *http.Request) {
	rows, err := c.d.Store.ArinaRatings.Notes(r.Context(), 1000)
	if err != nil {
		c.fail(w, r, "session notes", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}
