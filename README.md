# conn-sql

SQL resource for omcrgnt apps: DSN-only config, `vinovest/sqlx`, `XSAM/otelsql`, ctx-first API.

## Driver shim (application)

Import the driver shim for your database URL scheme (registers `database/sql` driver and DSN parsing):

```go
import _ "github.com/omcrgnt/conn-sql/postgres"
```

Future: `import _ "github.com/omcrgnt/conn-sql/mysql"` for `mysql://` URLs.

## Catalog

```go
type catalog struct {
    DB *connsql.DB `ecfg:"DB"`
    Tx port.Transactor // wire: same *connsql.DB implements port.Transactor
}
```

## Environment

| Variable | Description |
|----------|-------------|
| `CONN_SQL_DSN` | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `CONN_SQL_LABEL` | Resource label (otel / metrics) |
| `CONN_SQL_POOL_MAX_OPEN` | Max open conns (default 10) |
| `CONN_SQL_POOL_MAX_IDLE` | Max idle conns (default 5) |
| `CONN_SQL_POOL_MAX_LIFETIME` | Conn max lifetime (default 30m) |
| `CONN_SQL_POOL_MAX_IDLE_TIME` | Conn max idle time (default 5m) |

## API

| Method | Rows / affected | On mismatch |
|--------|-----------------|-------------|
| `GetOne` | exactly 1 read | `ErrNoRows` / `ErrMultipleRows` |
| `GetList` | 0..N read | always ok |
| `Exec` | any | no check |
| `ExecOne` | exactly 1 write | `ErrNoRows` / `ErrMultipleRows` + **rollback** (implicit tx) |

All methods take `context.Context` as the first argument (no `Context` suffix in names).

### Query

```go
var qUserByEmail = connsql.Q("user_by_email", `SELECT id, email FROM users WHERE email = $1`)
err := db.GetOne(ctx, qUserByEmail, &row, email)
```

`Query.Name()` labels Prometheus metrics; `Query.String()` is SQL (also in otel spans).

## Transactions

```go
err := db.WithTransaction(ctx, func(ctx context.Context) error {
    return db.Exec(ctx, qInsertUser, args...)
})
```

`db` implements `port.Transactor` via `WithinTransaction`.

Nested `WithTransaction` reuses the outer transaction.

## Adapter error mapping

Map in repository adapters, not in conn-sql:

| conn-sql | typical domain |
|----------|----------------|
| `ErrNoRows` | `ErrNotFound` |
| `ErrMultipleRows` | `ErrConflict` |

```go
if connsql.IsNotFound(err) {
    return domain.ErrNotFound
}
```

## Probe

`ProbeReady(ctx)` pings the database (ops readiness pattern).

## Docker (Postgres)

Fragment for local app / system tests: [`docker/service/postgres.yml`](docker/service/postgres.yml)
(single `postgres` service — migrations run from the Go app at startup, not a separate init
container).

```bash
docker compose -f docker/service/postgres.yml up -d
```

| Env | Default |
|-----|---------|
| `POSTGRES_USER` / `POSTGRES_PASSWORD` | `postgres` / `postgres` |
| `POSTGRES_DB` | `app` |
| `POSTGRES_PORT` | `5432` |

App compose via git `include` (`#main`):

```yaml
include:
  - path: https://github.com/omcrgnt/conn-sql.git#main:docker/service/postgres.yml
```

Or `extends` (rename / override, e.g. to scope to an `app` profile only):

```yaml
services:
  postgres:
    extends:
      file: path/to/conn-sql/docker/service/postgres.yml
      service: postgres
    profiles: ["app"]
```

`CONN_SQL_DSN` on the Go side points at this service by name, e.g.
`postgres://postgres:postgres@postgres:5432/app?sslmode=disable`.

## Related packages

- [`github.com/omcrgnt/port`](../port) — `Transactor` interface
