package adminapi

import (
	"net/http"
	"time"

	"github.com/bropines/rdpanel/internal/httpx"
)

func (c *b2bCore) handleArinaReport(w http.ResponseWriter, r *http.Request) {
	from, errFrom := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
	to, errTo := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
	if errFrom != nil || errTo != nil || !to.After(from) {
		badRequest(w, "from and to are required RFC 3339 times")
		return
	}
	rows, err := c.d.Store.ArinaRatings.TimeReport(r.Context(), from, to)
	if err != nil {
		c.fail(w, r, "time report", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}
