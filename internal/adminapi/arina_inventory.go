package adminapi

import (
	"net/http"

	"github.com/bropines/rdpanel/internal/httpx"
)

func (c *b2bCore) handleArinaInventory(w http.ResponseWriter, r *http.Request) {
	rows, err := c.d.Store.ArinaRatings.Inventory(r.Context())
	if err != nil {
		c.fail(w, r, "inventory", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}
