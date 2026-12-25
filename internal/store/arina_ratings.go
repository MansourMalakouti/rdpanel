package store

import (
	"context"
	"time"

	"github.com/bropines/rdpanel/internal/db"
)

// ArinaRatings is the arina_ratings repository.
type ArinaRatings struct {
	q   db.Querier
	now func() time.Time
}

// ArinaRating is a rating joined with its connection.
type ArinaRating struct {
	Company        string    `json:"company"`
	DeviceID       string    `json:"device_id"`
	ControllerID   string    `json:"technician_id"`
	ControllerName string    `json:"technician_name"`
	Stars          int       `json:"stars"`
	Reasons        string    `json:"reasons"`
	Comment        string    `json:"comment"`
	CreatedAt      time.Time `json:"created_at"`
}

// Rate attaches a rating to the newest unrated connection of the device that
// ended in the last day and lasted at least minDuration. peerID, when set,
// must match the technician. ErrNotFound when there is no such connection.
func (r *ArinaRatings) Rate(ctx context.Context, deviceID, peerID string, minDuration time.Duration,
	stars int, reasons, comment string) error {
	now := r.now()
	return expectOne(r.q.ExecContext(ctx, `INSERT INTO arina_ratings (audit_id, stars, reasons, comment, created_at)
		SELECT c.id, ?, ?, ?, ? FROM connection_audits c
		WHERE c.device_rustdesk_id = ? AND c.session_id <> '' AND c.ended_at IS NOT NULL AND c.ended_at >= ?
		AND c.ended_at - c.started_at >= ?
		AND (? = '' OR c.controller_rustdesk_id = ? OR c.controller_rustdesk_id = '')
		AND NOT EXISTS (SELECT 1 FROM arina_ratings x WHERE x.audit_id = c.id)
		ORDER BY c.id DESC LIMIT 1`,
		stars, reasons, comment, toMs(now), deviceID, toMs(now.Add(-24*time.Hour)),
		minDuration.Milliseconds(), peerID, peerID))
}

// List returns the newest ratings.
func (r *ArinaRatings) List(ctx context.Context, limit int) ([]ArinaRating, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT c.device_rustdesk_id, c.controller_rustdesk_id, c.controller_name,
		x.stars, x.reasons, x.comment, x.created_at, COALESCE(g.name, '')
		FROM arina_ratings x JOIN connection_audits c ON c.id = x.audit_id
		LEFT JOIN devices d ON d.rustdesk_id = c.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		ORDER BY x.created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaRating{}
	for rows.Next() {
		var a ArinaRating
		var at int64
		if err := rows.Scan(&a.DeviceID, &a.ControllerID, &a.ControllerName, &a.Stars, &a.Reasons,
			&a.Comment, &at, &a.Company); err != nil {
			return nil, mapErr(err)
		}
		a.CreatedAt = fromMs(at)
		out = append(out, a)
	}
	return out, mapErr(rows.Err())
}
