package store

import (
	"context"
	"time"
)

// ArinaDevice is the latest health report of a device.
type ArinaDevice struct {
	DeviceID  string    `json:"device_id"`
	Company   string    `json:"company"`
	Host      string    `json:"host"`
	Warnings  int       `json:"warnings"`
	Problems  int       `json:"problems"`
	Checks    string    `json:"checks"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SaveHealth replaces the report of a device.
func (r *ArinaRatings) SaveHealth(ctx context.Context, d *ArinaDevice) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO arina_health (device_rustdesk_id, host, warnings, problems,
		checks, updated_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (device_rustdesk_id) DO UPDATE SET host = excluded.host, warnings = excluded.warnings,
		problems = excluded.problems, checks = excluded.checks, updated_at = excluded.updated_at`,
		d.DeviceID, d.Host, d.Warnings, d.Problems, d.Checks, toMs(r.now()))
	return mapErr(err)
}

// Inventory lists the reports, devices with problems first.
func (r *ArinaRatings) Inventory(ctx context.Context) ([]ArinaDevice, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT h.device_rustdesk_id, COALESCE(g.name, ''), h.host, h.warnings,
		h.problems, h.checks, h.updated_at
		FROM arina_health h
		LEFT JOIN devices d ON d.rustdesk_id = h.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		ORDER BY h.problems DESC, h.warnings DESC, h.host`)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaDevice{}
	for rows.Next() {
		var d ArinaDevice
		var at int64
		if err := rows.Scan(&d.DeviceID, &d.Company, &d.Host, &d.Warnings, &d.Problems, &d.Checks, &at); err != nil {
			return nil, mapErr(err)
		}
		d.UpdatedAt = fromMs(at)
		out = append(out, d)
	}
	return out, mapErr(rows.Err())
}
