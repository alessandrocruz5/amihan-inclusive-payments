package store

import "context"

// Count runs a count(*) query on the store's pool. Test-only: the purge test counts child rows per case.
func (s *Store) Count(ctx context.Context, sql string, args ...any) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, sql, args...).Scan(&n)
	return n, err
}
