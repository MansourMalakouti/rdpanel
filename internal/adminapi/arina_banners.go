package adminapi

import (
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/bropines/rdpanel/internal/httpx"
	"github.com/bropines/rdpanel/internal/store"
)

const arinaMaxBanner = 2 << 20

func (c *b2bCore) registerArinaBanners(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(RequireAdmin)
		r.Get("/arina/banners", c.handleArinaBannerList)
		r.Post("/arina/banners", c.handleArinaBannerCreate)
		r.Patch("/arina/banners/{id}", c.handleArinaBannerUpdate)
		r.Delete("/arina/banners/{id}", c.handleArinaBannerDelete)
	})
}

func (c *b2bCore) handleArinaBannerList(w http.ResponseWriter, r *http.Request) {
	rows, err := c.d.Store.ArinaBanners.List(r.Context())
	if err != nil {
		c.fail(w, r, "list banners", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (c *b2bCore) handleArinaBannerCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title    string     `json:"title"`
		Image    []byte     `json:"image"` // base64 in JSON
		StartsAt *time.Time `json:"starts_at"`
		EndsAt   *time.Time `json:"ends_at"`
	}
	if !decodeBody(w, r, &req, 3<<20) {
		return
	}
	mime := http.DetectContentType(req.Image)
	if len(req.Image) == 0 || len(req.Image) > arinaMaxBanner || utf8.RuneCountInString(req.Title) > 100 ||
		(mime != "image/gif" && mime != "image/png" && mime != "image/jpeg") {
		badRequest(w, "a GIF, PNG or JPEG of at most 2 MB is required")
		return
	}
	b := store.ArinaBanner{Title: req.Title, StartsAt: req.StartsAt, EndsAt: req.EndsAt}
	if err := c.d.Store.ArinaBanners.Create(r.Context(), &b, mime, req.Image); err != nil {
		c.fail(w, r, "create banner", err)
		return
	}
	c.audit(r, "arina_banner.create", "arina_banner", b.ID, nil)
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": b.ID})
}

func (c *b2bCore) handleArinaBannerUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Active bool `json:"active"`
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		badRequest(w, "invalid id")
		return
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := c.d.Store.ArinaBanners.SetActive(r.Context(), id, req.Active); err != nil {
		c.fail(w, r, "update banner", err)
		return
	}
	c.audit(r, "arina_banner.update", "arina_banner", id, map[string]any{"active": req.Active})
	w.WriteHeader(http.StatusNoContent)
}

func (c *b2bCore) handleArinaBannerDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		badRequest(w, "invalid id")
		return
	}
	if err := c.d.Store.ArinaBanners.Delete(r.Context(), id); err != nil {
		c.fail(w, r, "delete banner", err)
		return
	}
	c.audit(r, "arina_banner.delete", "arina_banner", id, nil)
	w.WriteHeader(http.StatusNoContent)
}
