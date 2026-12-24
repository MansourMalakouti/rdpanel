package app

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/bropines/rdpanel/internal/httpx"
	"github.com/bropines/rdpanel/internal/store"
)

// registerArinaNotice serves the banners the ArinaDesk client polls (no sign-in).
func registerArinaNotice(r chi.Router, st *store.Store) {
	r.Get("/arina/notice.json", func(w http.ResponseWriter, req *http.Request) {
		rows, err := st.ArinaBanners.List(req.Context())
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		items := []map[string]any{}
		now := time.Now()
		for _, b := range rows {
			if !b.Active || (b.StartsAt != nil && now.Before(*b.StartsAt)) || (b.EndsAt != nil && now.After(*b.EndsAt)) {
				continue
			}
			id := strconv.FormatInt(b.ID, 10)
			items = append(items, map[string]any{"id": id, "title": b.Title, "image": "banner/" + id})
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	})
	r.Get("/arina/banner/{id}", func(w http.ResponseWriter, req *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(req, "id"), 10, 64)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		mime, image, err := st.ArinaBanners.Image(req.Context(), id)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Cache-Control", "max-age=300")
		_, _ = w.Write(image)
	})
}
