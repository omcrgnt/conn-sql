package connsql

import (
	"context"
	"errors"
)

// ProbeReady reports database traffic readiness via Ping.
func (db *DB) ProbeReady(ctx context.Context) error {
	if db == nil || db.sqlx == nil {
		return errors.New("connsql: db not initialized")
	}
	return db.sqlx.PingContext(ctx)
}
