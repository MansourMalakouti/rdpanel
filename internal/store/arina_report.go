package store

import (
	"context"
	"time"
)

// ArinaTime is the support time one technician spent on one company.
type ArinaTime struct {
	Company    string `json:"company"`
	Technician string `json:"technician"`
	Sessions   int    `json:"sessions"`
	Seconds    int64  `json:"seconds"`
}

// TimeReport sums finished connections that started in [from, to). The company
// is the device group.
func (r *ArinaRatings) TimeReport(ctx context.Context, from, to time.Time) ([]ArinaTime, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT COALESCE(g.name, ''),
		COALESCE(NULLIF(c.controller_name, ''), c.controller_rustdesk_id),
		COUNT(*), CAST(SUM(c.ended_at - c.started_at) / 1000 AS BIGINT)
		FROM connection_audits c
		LEFT JOIN devices d ON d.rustdesk_id = c.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		WHERE c.session_id <> '' AND c.ended_at IS NOT NULL AND c.started_at >= ? AND c.started_at < ?
		GROUP BY 1, 2 ORDER BY 1, 2`, toMs(from), toMs(to))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaTime{}
	for rows.Next() {
		var t ArinaTime
		if err := rows.Scan(&t.Company, &t.Technician, &t.Sessions, &t.Seconds); err != nil {
			return nil, mapErr(err)
		}
		out = append(out, t)
	}
	return out, mapErr(rows.Err())
}

// GroupDevices returns the RustDesk ids of the devices in a group.
func (r *ArinaRatings) GroupDevices(ctx context.Context, group string) (map[string]bool, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT d.rustdesk_id FROM devices d
		JOIN device_groups g ON g.id = d.device_group_id WHERE g.name = ?`, group)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, mapErr(err)
		}
		out[id] = true
	}
	return out, mapErr(rows.Err())
}
