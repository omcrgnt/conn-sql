package connsql

import "context"

// Exec runs a write without checking rows affected.
func (db *DB) Exec(ctx context.Context, q Query, args ...any) error {
	if err := q.validate(); err != nil {
		return err
	}
	return db.observe(q, "exec", func() error {
		_, err := db.runner(ctx).ExecContext(ctx, q.String(), args...)
		return err
	})
}

// ExecOne runs a write and requires exactly one affected row.
// Always runs inside a transaction when not already in [WithTransaction]; rolls back on != 1.
func (db *DB) ExecOne(ctx context.Context, q Query, args ...any) error {
	run := func(ctx context.Context) error {
		if err := q.validate(); err != nil {
			return err
		}
		return db.observe(q, "exec_one", func() error {
			res, err := db.runner(ctx).ExecContext(ctx, q.String(), args...)
			if err != nil {
				return err
			}
			n, err := rowsAffected(res)
			return mapRowsAffected(n, err)
		})
	}
	if inTransaction(ctx) {
		return run(ctx)
	}
	return db.WithTransaction(ctx, run)
}
