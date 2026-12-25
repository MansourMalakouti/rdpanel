package store

import (
	"context"
	"database/sql"
	"time"
)

// ArinaAccess is one grant. Password is empty once it is over.
type ArinaAccess struct {
	DeviceID  string     `json:"device_id"`
	Host      string     `json:"host"`
	Password  string     `json:"password"`
	GrantedAt time.Time  `json:"granted_at"`
	Until     time.Time  `json:"until"`
	RevokedAt *time.Time `json:"revoked_at"`
}

// forgetPasswords clears the passwords of grants that are over.
func (r *ArinaRatings) forgetPasswords(ctx context.Context) error {
	_, err := r.q.ExecContext(ctx, `UPDATE arina_access SET password = ''
		WHERE password <> '' AND (until_at <= ? OR revoked_at IS NOT NULL)`, toMs(r.now()))
	return mapErr(err)
}

// Grant ends the device's running grant and, when d is positive, starts one.
func (r *ArinaRatings) Grant(ctx context.Context, deviceID, password string, d time.Duration) error {
	now := r.now()
	if _, err := r.q.ExecContext(ctx, `UPDATE arina_access SET revoked_at = ?
		WHERE device_rustdesk_id = ? AND revoked_at IS NULL AND until_at > ?`,
		toMs(now), deviceID, toMs(now)); err != nil {
		return mapErr(err)
	}
	if d > 0 {
		if _, err := r.q.ExecContext(ctx, `INSERT INTO arina_access (device_rustdesk_id, password, granted_at,
			until_at) VALUES (?, ?, ?, ?)`, deviceID, password, toMs(now), toMs(now.Add(d))); err != nil {
			return mapErr(err)
		}
	}
	return r.forgetPasswords(ctx)
}

// Grants lists the newest grants.
func (r *ArinaRatings) Grants(ctx context.Context, limit int) ([]ArinaAccess, error) {
	if err := r.forgetPasswords(ctx); err != nil {
		return nil, err
	}
	rows, err := r.q.QueryContext(ctx, `SELECT a.device_rustdesk_id, COALESCE(h.host, ''), a.password,
		a.granted_at, a.until_at, a.revoked_at
		FROM arina_access a
		LEFT JOIN arina_health h ON h.device_rustdesk_id = a.device_rustdesk_id
		ORDER BY a.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaAccess{}
	for rows.Next() {
		var a ArinaAccess
		var granted, until int64
		var revoked sql.NullInt64
		if err := rows.Scan(&a.DeviceID, &a.Host, &a.Password, &granted, &until, &revoked); err != nil {
			return nil, mapErr(err)
		}
		a.GrantedAt, a.Until, a.RevokedAt = fromMs(granted), fromMs(until), ptrMs(revoked)
		out = append(out, a)
	}
	return out, mapErr(rows.Err())
}
