package connsql

import "context"

// GetOne loads exactly one row into dest (*T).
// Returns [ErrNoRows] or [ErrMultipleRows] when row count is not one.
func (db *DB) GetOne(ctx context.Context, q Query, dest any, args ...any) error {
	if err := q.validate(); err != nil {
		return err
	}
	return db.observe(q, "get_one", func() error {
		err := db.runner(ctx).GetContext(ctx, dest, q.String(), args...)
		return mapGetOneErr(err)
	})
}

// GetList loads zero or more rows into dest (*[]T).
func (db *DB) GetList(ctx context.Context, q Query, dest any, args ...any) error {
	if err := q.validate(); err != nil {
		return err
	}
	return db.observe(q, "get_list", func() error {
		return db.runner(ctx).SelectContext(ctx, dest, q.String(), args...)
	})
}
