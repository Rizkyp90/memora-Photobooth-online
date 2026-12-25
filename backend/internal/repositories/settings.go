package repositories

import (
	"context"
	"database/sql"
)

type SettingsRepository struct{ db *sql.DB }

func NewSettingsRepository(db *sql.DB) *SettingsRepository { return &SettingsRepository{db: db} }

// EnsureDefaults inserts keys that do not exist yet. Existing values, which an
// admin may have edited, are never overwritten.
func (r *SettingsRepository) EnsureDefaults(ctx context.Context, defaults map[string]string) error {
	for k, v := range defaults {
		if _, err := r.db.ExecContext(ctx,
			"INSERT IGNORE INTO system_settings (setting_key, setting_value) VALUES (?, ?)", k, v); err != nil {
			return err
		}
	}
	return nil
}

// Set writes the given keys in one transaction, creating missing ones.
func (r *SettingsRepository) Set(ctx context.Context, values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for k, v := range values {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO system_settings (setting_key, setting_value) VALUES (?, ?) ON DUPLICATE KEY UPDATE setting_value = VALUES(setting_value)",
			k, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SettingsRepository) All(ctx context.Context) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT setting_key, setting_value FROM system_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
