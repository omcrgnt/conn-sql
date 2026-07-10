// Package postgres registers Postgres DSN schemes and the pgx database/sql driver.
//
// Import for side effects in the application composition root:
//
//	import _ "github.com/omcrgnt/conn-sql/postgres"
package postgres

import (
	connsql "github.com/omcrgnt/conn-sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func init() {
	connsql.MustRegisterDSN(connsql.DSNScheme{
		Schemes: []string{"postgres", "postgresql"},
		Driver:  "pgx",
		Dialect: "postgres",
	})
}
