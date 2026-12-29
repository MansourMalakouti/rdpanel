package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// arinaOnline is how recent a heartbeat must be for a device to count as on.
const arinaOnline = 2 * time.Minute

// arinaSessionMax bounds how long a session without an end still counts: a
// client that lost power never reports the end.
const arinaSessionMax = 12 * time.Hour

// ArinaCustomer is one customer device in the technician's list.
type ArinaCustomer struct {
	DeviceID string `json:"device_id"`
	Company  string `json:"company"`
	Host     string `json:"host"`
	User     string `json:"user"`
	OS       string `json:"os"`
	Online   bool   `json:"online"`
	Problems int    `json:"problems"`
	Warnings int    `json:"warnings"`
	// Technician names who is connected to the device right now.
	Technician string `json:"technician"`
}

// ArinaDossier is what a technician reads before connecting.
type ArinaDossier struct {
	Checks  json.RawMessage `json:"checks"`
	Apps    []ArinaApp      `json:"apps"`
	History []ArinaNote     `json:"history"`
}

// Customers lists the devices that sent a health report, by company and name.
func (r *ArinaRatings) Customers(ctx context.Context) ([]ArinaCustomer, error) {
	// read first: the database may allow only one open query at a time
	busy, err := r.connected(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.q.QueryContext(ctx, `SELECT h.device_rustdesk_id, COALESCE(g.name, ''), h.host,
		COALESCE(d.os_username, ''), COALESCE(d.os, ''), COALESCE(d.last_seen_at, 0), h.problems, h.warnings
		FROM arina_health h
		JOIN devices d ON d.rustdesk_id = h.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		ORDER BY COALESCE(g.name, ''), h.host`)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	since := toMs(r.now().Add(-arinaOnline))
	out := []ArinaCustomer{}
	for rows.Next() {
		var c ArinaCustomer
		var seen int64
		if err := rows.Scan(&c.DeviceID, &c.Company, &c.Host, &c.User, &c.OS, &seen,
			&c.Problems, &c.Warnings); err != nil {
			return nil, mapErr(err)
		}
		c.Online = seen >= since
		if c.Online && busy[c.DeviceID] != "" {
			c.Technician = busy[c.DeviceID]
			// shown in the user line, so that older clients show it too
			c.User = "🟠 " + c.Technician + " متصل است · " + c.User
		}
		out = append(out, c)
	}
	return out, mapErr(rows.Err())
}

// connected maps each device in a session to the names of who is connected.
func (r *ArinaRatings) connected(ctx context.Context) (map[string]string, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT device_rustdesk_id,
		COALESCE(NULLIF(controller_name, ''), controller_rustdesk_id)
		FROM connection_audits
		WHERE ended_at IS NULL AND started_at >= ?
		ORDER BY id`, toMs(r.now().Add(-arinaSessionMax)))
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := map[string]string{}
	seen := map[[2]string]bool{}
	for rows.Next() {
		var device, name string
		if err := rows.Scan(&device, &name); err != nil {
			return nil, mapErr(err)
		}
		if name == "" || seen[[2]string{device, name}] {
			continue
		}
		seen[[2]string{device, name}] = true
		if out[device] != "" {
			name = out[device] + "، " + name
		}
		out[device] = name
	}
	return out, mapErr(rows.Err())
}

// Dossier collects the health report, software and support history of a device.
// Parts the device never reported stay empty.
func (r *ArinaRatings) Dossier(ctx context.Context, deviceID string) (*ArinaDossier, error) {
	d := &ArinaDossier{Checks: json.RawMessage(`[]`), Apps: []ArinaApp{}, History: []ArinaNote{}}
	var checks, items string
	err := r.q.QueryRowContext(ctx, `SELECT checks FROM arina_health WHERE device_rustdesk_id = ?`,
		deviceID).Scan(&checks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, mapErr(err)
	}
	if json.Valid([]byte(checks)) {
		d.Checks = json.RawMessage(checks)
	}
	err = r.q.QueryRowContext(ctx, `SELECT items FROM arina_software WHERE device_rustdesk_id = ?`,
		deviceID).Scan(&items)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, mapErr(err)
	}
	if items != "" {
		if err := json.Unmarshal([]byte(items), &d.Apps); err != nil {
			return nil, err
		}
	}
	rows, err := r.q.QueryContext(ctx, `SELECT COALESCE(NULLIF(c.controller_name, ''), c.controller_rustdesk_id),
		n.result, n.body, n.ticket, c.started_at
		FROM arina_notes n
		JOIN connection_audits c ON c.id = n.audit_id
		WHERE c.device_rustdesk_id = ? AND n.result <> 'skipped'
		ORDER BY c.id DESC LIMIT 20`, deviceID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		n := ArinaNote{DeviceID: deviceID}
		var at int64
		if err := rows.Scan(&n.Technician, &n.Result, &n.Body, &n.Ticket, &at); err != nil {
			return nil, mapErr(err)
		}
		n.StartedAt = fromMs(at)
		d.History = append(d.History, n)
	}
	return d, mapErr(rows.Err())
}
