package repositories

import (
	"context"
	"database/sql"
)

type AuditRepository struct{ db *sql.DB }

func NewAuditRepository(db *sql.DB) *AuditRepository { return &AuditRepository{db: db} }

func (r *AuditRepository) Log(ctx context.Context, action, target string) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO admin_audit_log (action, target) VALUES (?, ?)", action, target)
	return err
}
