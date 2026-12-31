# conn-sql — developer guide

Status: draft. Generated for org-wide developer automation; review before converting the PR.

## Purpose

SQL resource providing DSN-only configuration over `vinovest/sqlx` and `XSAM/otelsql`. Implements context-first API with built-in query metrics and strict one-row semantics. Drivers are wired via blank-import shims (e.g., `postgres/`) to register DSN schemes.

## Core types

| Entity | Role |
| --- | --- |
| `DB` | SQL connection resource: `GetOne`, `GetList`, `Exec`, `ExecOne`, `WithTransaction`, `WithinTransaction`, `ProbeReady`, `Close`, `Label()`, `SQLDB()` |
| `Config` | Configuration struct with `Label` (common.Label), `DSN` (DSN), `Pool` (PoolConfig); implements `Build()` for `*DB` |
| `PoolConfig` | Connection pool settings: `MaxOpen`, `MaxIdle`, `MaxLifetime`, `MaxIdleTime` (non-negative, with `Usage()`/`Validate()`); types `MaxOpenConns`, `MaxIdleConns`, `ConnMaxLifetime`, `ConnMaxIdleTime` |
| `DSN` | Database connection string type with `Validate()` and `String()` |
| `DSNScheme` | DSN scheme registration: `Schemes []string`, `Driver`, `Dialect` |
| `MustRegisterDSN(s DSNScheme)` | Registers DSN scheme globally; panics on invalid input |
| `Q(name, sql string) Query` | Creates named query for metrics; `name` becomes metric label |
| `Query` | Named query wrapper with `Name()` and `String()` methods |
| `ErrNoRows` / `ErrMultipleRows` | Strict one-row semantics errors |
| `IsNotFound(err) bool` | Maps errors to domain "not found" condition |
| `port.Transactor` via `WithinTransaction(ctx, fn)` | Transaction context for repositories; nested calls reuse outer transaction |

## Usage

Blank-import driver shim in composition root:

```go
import _ "github.com/omcrgnt/conn-sql/postgres"
```

Add database to catalog with ecfg tag:

```go
type app struct {
    DB *connsql.DB `ecfg:"DB"`
}
```

Set environment variables with prefix:

```bash
export APP_DB_DSN="postgres://user:pass@localhost/dbname"
export APP_DB_LABEL="my-service-db"
export APP_DB_POOL_MAX_OPEN=20
```

Define named queries for metrics:

```go
var qUserByEmail = connsql.Q("user_by_email", "SELECT id, email FROM users WHERE email = $1")
var qCreateUser = connsql.Q("create_user", "INSERT INTO users (email) VALUES ($1)")
```

Read exactly one row:

```go
type User struct {
    ID    int    `db:"id"`
    Email string `db:"email"`
}

var user User
err := db.GetOne(ctx, qUserByEmail, &user, email)
if err != nil {
    if connsql.IsNotFound(err) {
        // handle not found
    }
    return err
}
```

Execute with strict one-row semantics:

```go
err := db.ExecOne(ctx, qCreateUser, email)
```

Wrap operations in transaction:

```go
var qUpdateStats = connsql.Q("update_stats", "UPDATE stats SET count = $1")

err := db.WithTransaction(ctx, func(ctx context.Context) error {
    err := db.ExecOne(ctx, qCreateUser, email)
    if err != nil {
        return err
    }
    return db.ExecOne(ctx, qUpdateStats, stats)
})
```

Repository using `port.Transactor`:

```go
type UserRepository struct {
    db *connsql.DB
}

func (r *UserRepository) Create(ctx context.Context, email string) error {
    return r.db.WithinTransaction(ctx, func(ctx context.Context) error {
        return r.db.ExecOne(ctx, qCreateUser, email)
    })
}
```

## Rules

1. Blank-import the driver shim (e.g., `conn-sql/postgres`) before calling `ParseDSN` or `Config.Build()`.
2. Define queries as package-level variables using `Q(name, sql)`; the `name` becomes a low-cardinality metric label.
3. Use `GetOne` when expecting exactly one row; use `ExecOne` for writes that must affect exactly one row.
4. Handle `IsNotFound(err)` for strict one-row semantics errors; map to domain errors in repository adapters. Note: `IsNotFound` covers only `ErrNoRows`; `ErrMultipleRows` must be handled separately.
5. All read/write methods (`GetOne`, `GetList`, `Exec`, `ExecOne`) inside `WithTransaction` automatically use the transaction from context.
6. `Close` is idempotent and safe to call multiple times.

## Integration

- Implements `app.Configurable` path: `BuildConfig() → &Config{}`, then `Config.Build() → *DB` after ecfg loads.
- Environment keys: `<PREFIX>_DB_DSN`, `<PREFIX>_DB_LABEL`, `<PREFIX>_DB_POOL_MAX_OPEN`, `<PREFIX>_DB_POOL_MAX_IDLE`, `<PREFIX>_DB_POOL_MAX_LIFETIME`, `<PREFIX>_DB_POOL_MAX_IDLE_TIME`.
- Injects `*connsql.DB` via `sdi.Resolve`; `port.Transactor` gives a transaction boundary interface; concrete execution goes through the injected `*connsql.DB`.
- Metrics: `conn_sql_query_duration_seconds{query,op}` (Histogram), `conn_sql_query_total{query,op,status}` (Counter).
- Dependencies from `go.mod`: `vinovest/sqlx v1.7.2`, `XSAM/otelsql v0.42.0`, `jackc/pgx/v5 v5.7.5` (via `postgres/`), `omcrgnt/app v0.21.2`, `omcrgnt/port v0.1.0`, `prometheus/client_golang v1.23.2`.
