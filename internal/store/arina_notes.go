package store

import (
	"context"
	"time"
)

// ArinaNote is a note joined with its connection.
type ArinaNote struct {
	AuditID    int64     `json:"audit_id"`
	DeviceID   string    `json:"device_id"`
	Company    string    `json:"company"`
	Host       string    `json:"host"`
	Technician string    `json:"technician"`
	Result     string    `json:"result"`
	Body       string    `json:"body"`
	Ticket     string    `json:"ticket"`
	StartedAt  time.Time `json:"started_at"`
}

// PendingNote is the newest connection this technician finished in the last day
// that lasted a minute and has no note. ErrNotFound when there is none.
func (r *ArinaRatings) PendingNote(ctx context.Context, controllerID string) (*ArinaNote, error) {
	var n ArinaNote
	err := r.q.QueryRowContext(ctx, `SELECT c.id, c.device_rustdesk_id, COALESCE(h.host, '')
		FROM connection_audits c
		LEFT JOIN arina_health h ON h.device_rustdesk_id = c.device_rustdesk_id
		WHERE c.controller_rustdesk_id = ? AND c.session_id <> '' AND c.ended_at IS NOT NULL
		AND c.ended_at >= ? AND c.ended_at - c.started_at >= 60000
		AND NOT EXISTS (SELECT 1 FROM arina_notes x WHERE x.audit_id = c.id)
		ORDER BY c.id DESC LIMIT 1`, controllerID, toMs(r.now().Add(-24*time.Hour))).
		Scan(&n.AuditID, &n.DeviceID, &n.Host)
	if err != nil {
		return nil, mapErr(err)
	}
	return &n, nil
}

// AddNote stores the note of a connection the technician made and returns the
// device it was on. ErrNotFound for someone else's or an already noted one.
func (r *ArinaRatings) AddNote(ctx context.Context, auditID int64, controllerID, result, body string) (string, error) {
	var device string
	err := r.q.QueryRowContext(ctx, `SELECT device_rustdesk_id FROM connection_audits
		WHERE id = ? AND controller_rustdesk_id = ?`, auditID, controllerID).Scan(&device)
	if err != nil {
		return "", mapErr(err)
	}
	return device, expectOne(r.q.ExecContext(ctx, `INSERT INTO arina_notes (audit_id, result, body, created_at)
		VALUES (?, ?, ?, ?) ON CONFLICT (audit_id) DO NOTHING`, auditID, result, body, toMs(r.now())))
}

// SetNoteTicket remembers the ticket a note was copied to.
func (r *ArinaRatings) SetNoteTicket(ctx context.Context, auditID int64, ticket string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE arina_notes SET ticket = ? WHERE audit_id = ?`, ticket, auditID)
	return mapErr(err)
}

// Notes lists the newest written notes; skipped ones are left out.
func (r *ArinaRatings) Notes(ctx context.Context, limit int) ([]ArinaNote, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT c.id, c.device_rustdesk_id, COALESCE(g.name, ''),
		COALESCE(h.host, ''), COALESCE(NULLIF(c.controller_name, ''), c.controller_rustdesk_id),
		n.result, n.body, n.ticket, c.started_at
		FROM arina_notes n
		JOIN connection_audits c ON c.id = n.audit_id
		LEFT JOIN devices d ON d.rustdesk_id = c.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		LEFT JOIN arina_health h ON h.device_rustdesk_id = c.device_rustdesk_id
		WHERE n.result <> 'skipped'
		ORDER BY c.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaNote{}
	for rows.Next() {
		var n ArinaNote
		var at int64
		if err := rows.Scan(&n.AuditID, &n.DeviceID, &n.Company, &n.Host, &n.Technician, &n.Result,
			&n.Body, &n.Ticket, &at); err != nil {
			return nil, mapErr(err)
		}
		n.StartedAt = fromMs(at)
		out = append(out, n)
	}
	return out, mapErr(rows.Err())
}
