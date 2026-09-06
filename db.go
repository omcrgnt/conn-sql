package connsql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/XSAM/otelsql"
	"github.com/omcrgnt/app"
	"github.com/vinovest/sqlx"
	"go.opentelemetry.io/otel/metric"
)

// DB is the SQL database resource. Catalog field: *DB (Configurable).
type DB struct {
	sqlx   *sqlx.DB
	sqlDB  *sql.DB
	label  string
	reg    metric.Registration
	closed bool
}

var _ app.Configurable = (*DB)(nil)

// BuildConfig returns the config spec for materialize.
func (*DB) BuildConfig() (app.Materializer, error) {
	return &Config{}, nil
}

// Label returns the configured resource label.
func (db *DB) Label() string {
	return db.label
}

// SQLDB returns the underlying *sql.DB — the same pool every other DB
// method uses — for callers that need to hand it to a database/sql-
// compatible library directly (e.g. a schema-migration engine) rather than
// go through connsql's own Query/Exec helpers.
func (db *DB) SQLDB() *sql.DB {
	return db.sqlDB
}

// Close closes the connection pool.
func (db *DB) Close(_ context.Context) error {
	if db == nil || db.closed {
		return nil
	}
	db.closed = true
	if db.reg != nil {
		_ = db.reg.Unregister()
	}
	if db.sqlDB != nil {
		return db.sqlDB.Close()
	}
	return nil
}

func (cfg *Config) Build() (any, error) {
	if err := cfg.DSN.Validate(); err != nil {
		return nil, err
	}
	meta, err := ParseDSN(cfg.DSN.String())
	if err != nil {
		return nil, err
	}

	label := cfg.Label.GetValue()
	opts := otelOptions(label)

	sqlDB, err := otelsql.Open(meta.Driver, cfg.DSN.String(), opts...)
	if err != nil {
		return nil, fmt.Errorf("connsql: open: %w", err)
	}

	reg, err := otelsql.RegisterDBStatsMetrics(sqlDB, opts...)
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("connsql: register db metrics: %w", err)
	}

	pool := cfg.Pool.withDefaults()
	pool.apply(sqlDB)

	sqlxDB := sqlx.NewDb(sqlDB, meta.Dialect)

	return &DB{
		sqlx:  sqlxDB,
		sqlDB: sqlDB,
		label: label,
		reg:   reg,
	}, nil
}

// NewTestDB constructs a DB from an existing sqlx handle (tests only).
func NewTestDB(sqlxDB *sqlx.DB) *DB {
	return &DB{sqlx: sqlxDB, sqlDB: sqlxDB.DB}
}

type runner interface {
	GetContext(ctx context.Context, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (db *DB) runner(ctx context.Context) runner {
	if tx, ok := txFromContext(ctx); ok {
		return tx
	}
	return db.sqlx
}

func (db *DB) observe(q Query, op string, fn func() error) error {
	if q.Name() == "" {
		return fn()
	}
	start := time.Now()
	err := fn()
	recordQuery(q.Name(), op, err, time.Since(start))
	return err
}
