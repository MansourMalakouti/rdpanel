package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// ArinaApp is one installed program.
type ArinaApp struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Publisher string `json:"publisher"`
	Date      string `json:"date"`
}

// ArinaSoftware is the software of one device.
type ArinaSoftware struct {
	DeviceID  string     `json:"device_id"`
	Company   string     `json:"company"`
	Host      string     `json:"host"`
	OS        string     `json:"os"`
	Items     []ArinaApp `json:"items"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// ArinaChange is a program that appeared, changed or went away. A nil old
// version means installed, a nil new version removed.
type ArinaChange struct {
	DeviceID   string    `json:"device_id"`
	Host       string    `json:"host"`
	Name       string    `json:"name"`
	OldVersion *string   `json:"old_version"`
	NewVersion *string   `json:"new_version"`
	At         time.Time `json:"at"`
}

// versions maps each name to its installed versions, joined.
func versions(items []ArinaApp) map[string]string {
	all := map[string][]string{}
	for _, a := range items {
		all[a.Name] = append(all[a.Name], a.Version)
	}
	out := map[string]string{}
	for name, v := range all {
		slices.Sort(v)
		out[name] = strings.Join(slices.Compact(v), ", ")
	}
	return out
}

// SaveSoftware replaces the list of a device and records what changed. The
// first list of a device records nothing.
func (r *ArinaRatings) SaveSoftware(ctx context.Context, s *ArinaSoftware) error {
	raw, err := json.Marshal(s.Items)
	if err != nil {
		return err
	}
	var previous string
	err = r.q.QueryRowContext(ctx, `SELECT items FROM arina_software WHERE device_rustdesk_id = ?`,
		s.DeviceID).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return mapErr(err)
	}
	now := toMs(r.now())
	var old []ArinaApp
	if previous != "" && json.Unmarshal([]byte(previous), &old) == nil {
		before, after := versions(old), versions(s.Items)
		add := func(name string, from, to any) error {
			_, err := r.q.ExecContext(ctx, `INSERT INTO arina_software_changes (device_rustdesk_id, name,
				old_version, new_version, at) VALUES (?, ?, ?, ?, ?)`, s.DeviceID, name, from, to, now)
			return mapErr(err)
		}
		for name, v := range after {
			was, ok := before[name]
			switch {
			case !ok:
				err = add(name, nil, v)
			case was != v:
				err = add(name, was, v)
			}
			if err != nil {
				return err
			}
		}
		for name, was := range before {
			if _, ok := after[name]; !ok {
				if err := add(name, was, nil); err != nil {
					return err
				}
			}
		}
	}
	_, err = r.q.ExecContext(ctx, `INSERT INTO arina_software (device_rustdesk_id, host, os, items, updated_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (device_rustdesk_id) DO UPDATE SET host = excluded.host,
		os = excluded.os, items = excluded.items, updated_at = excluded.updated_at`,
		s.DeviceID, s.Host, s.OS, string(raw), now)
	return mapErr(err)
}

// Software lists every device's programs.
func (r *ArinaRatings) Software(ctx context.Context) ([]ArinaSoftware, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT s.device_rustdesk_id, COALESCE(g.name, ''), s.host, s.os,
		s.items, s.updated_at
		FROM arina_software s
		LEFT JOIN devices d ON d.rustdesk_id = s.device_rustdesk_id
		LEFT JOIN device_groups g ON g.id = d.device_group_id
		ORDER BY s.host`)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaSoftware{}
	for rows.Next() {
		var s ArinaSoftware
		var items string
		var at int64
		if err := rows.Scan(&s.DeviceID, &s.Company, &s.Host, &s.OS, &items, &at); err != nil {
			return nil, mapErr(err)
		}
		if err := json.Unmarshal([]byte(items), &s.Items); err != nil {
			return nil, err
		}
		s.UpdatedAt = fromMs(at)
		out = append(out, s)
	}
	return out, mapErr(rows.Err())
}

// SoftwareChanges returns the newest changes.
func (r *ArinaRatings) SoftwareChanges(ctx context.Context, limit int) ([]ArinaChange, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT c.device_rustdesk_id, COALESCE(s.host, ''), c.name,
		c.old_version, c.new_version, c.at
		FROM arina_software_changes c
		LEFT JOIN arina_software s ON s.device_rustdesk_id = c.device_rustdesk_id
		ORDER BY c.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []ArinaChange{}
	for rows.Next() {
		var c ArinaChange
		var from, to sql.NullString
		var at int64
		if err := rows.Scan(&c.DeviceID, &c.Host, &c.Name, &from, &to, &at); err != nil {
			return nil, mapErr(err)
		}
		if from.Valid {
			c.OldVersion = &from.String
		}
		if to.Valid {
			c.NewVersion = &to.String
		}
		c.At = fromMs(at)
		out = append(out, c)
	}
	return out, mapErr(rows.Err())
}
