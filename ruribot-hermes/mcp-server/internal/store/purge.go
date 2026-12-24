package store

import (
	"context"
	"time"
)

// RetentionDays is how long borrower data is kept after a case's last activity (D24). A failed or
// skipped run keeps data longer, so this is never a guarantee.
const RetentionDays = 30

// PurgeCounts is what one Purge deleted. Only counts are ever logged.
type PurgeCounts struct{ Cases, Audit, Consents int64 }

// Purge deletes, in one transaction, every case whose newest timeline entry (or, with none, its
// creation) is older than RetentionDays, whatever its status, with all its child rows; audit rows older
// than that; and old consents whose account has no case left. It deletes only: it never rewrites a row,
// and it never touches core_* or schema_migrations.
func (s *Store) Purge(ctx context.Context) (PurgeCounts, error) {
	var pc PurgeCounts
	cutoff := s.Now().Add(-RetentionDays * 24 * time.Hour)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return pc, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockPurge); err != nil {
		return pc, err
	}
	var ids []int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(array_agg(id), '{}') FROM cases
  WHERE COALESCE((SELECT max(at) FROM timeline WHERE case_id = cases.id), created_at) < $1`,
		cutoff).Scan(&ids); err != nil {
		return pc, err
	}
	if len(ids) > 0 {
		for _, q := range []string{
			"DELETE FROM document_files WHERE document_id IN (SELECT id FROM documents WHERE case_id = ANY($1))",
			"DELETE FROM documents WHERE case_id = ANY($1)",
			"DELETE FROM packets WHERE case_id = ANY($1)",
			"DELETE FROM decisions WHERE case_id = ANY($1)",
			"DELETE FROM timeline WHERE case_id = ANY($1)",
			"DELETE FROM notifications WHERE case_id = ANY($1)",
		} {
			if _, err := tx.Exec(ctx, q, ids); err != nil {
				return pc, err
			}
		}
		tag, err := tx.Exec(ctx, "DELETE FROM cases WHERE id = ANY($1)", ids)
		if err != nil {
			return pc, err
		}
		pc.Cases = tag.RowsAffected()
	}
	tag, err := tx.Exec(ctx, "DELETE FROM audit WHERE at < $1", cutoff)
	if err != nil {
		return pc, err
	}
	pc.Audit = tag.RowsAffected()
	tag, err = tx.Exec(ctx, `DELETE FROM consents c WHERE at < $1
  AND NOT EXISTS (SELECT 1 FROM cases WHERE tg_user_id = c.tg_user_id)`, cutoff)
	if err != nil {
		return pc, err
	}
	pc.Consents = tag.RowsAffected()
	if err := tx.Commit(ctx); err != nil {
		return PurgeCounts{}, err
	}
	return pc, nil
}
