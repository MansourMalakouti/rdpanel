package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/bropines/rdpanel/internal/db"
)

// ArinaBanners is the arina_banners repository.
type ArinaBanners struct {
	q   db.Querier
	now func() time.Time
}

// ArinaBanner is a banner without its picture.
type ArinaBanner struct {
	ID       int64      `json:"id"`
	Title    string     `json:"title"`
	Active   bool       `json:"active"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

// Create stores a banner.
func (r *ArinaBanners) Create(ctx context.Context, b *ArinaBanner, mime string, image []byte) error {
	return mapErr(r.q.QueryRowContext(ctx, `INSERT INTO arina_banners (title, mime, image, active, starts_at,
		ends_at, created_at) VALUES (?, ?, ?, 1, ?, ?, ?) RETURNING id`,
		b.Title, mime, image, nullMs(b.StartsAt), nullMs(b.EndsAt), toMs(r.now())).Scan(&b.ID))
}

// List returns all banners, newest first.
func (r *ArinaBanners) List(ctx context.Context) ([]ArinaBanner, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT id, title, active, starts_at, ends_at FROM arina_banners
		ORDER BY id DESC`)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaBanner{}
	for rows.Next() {
		var b ArinaBanner
		var active int
		var starts, ends sql.NullInt64
		if err := rows.Scan(&b.ID, &b.Title, &active, &starts, &ends); err != nil {
			return nil, mapErr(err)
		}
		b.Active, b.StartsAt, b.EndsAt = active != 0, ptrMs(starts), ptrMs(ends)
		out = append(out, b)
	}
	return out, mapErr(rows.Err())
}

// Image returns the picture of a banner.
func (r *ArinaBanners) Image(ctx context.Context, id int64) (mime string, image []byte, err error) {
	err = r.q.QueryRowContext(ctx, `SELECT mime, image FROM arina_banners WHERE id = ?`, id).Scan(&mime, &image)
	return mime, image, mapErr(err)
}

// SetActive shows or hides a banner.
func (r *ArinaBanners) SetActive(ctx context.Context, id int64, active bool) error {
	v := 0
	if active {
		v = 1
	}
	return expectOne(r.q.ExecContext(ctx, `UPDATE arina_banners SET active = ? WHERE id = ?`, v, id))
}

// Delete removes a banner.
func (r *ArinaBanners) Delete(ctx context.Context, id int64) error {
	return expectOne(r.q.ExecContext(ctx, `DELETE FROM arina_banners WHERE id = ?`, id))
}
