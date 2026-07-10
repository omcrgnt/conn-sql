package connsql

import (
	"fmt"
	"net/url"
	"strings"
)

// DSN is a Postgres connection URL.
type DSN string

func (DSN) Usage() string {
	return "Postgres connection URL (postgres://user:pass@host:port/db?sslmode=disable)"
}

func (d DSN) Validate() error {
	if strings.TrimSpace(string(d)) == "" {
		return fmt.Errorf("dsn is required")
	}
	_, err := ParseDSN(string(d))
	return err
}

func (d DSN) String() string {
	return string(d)
}

// Meta describes how to open a parsed Postgres DSN.
type Meta struct {
	Driver  string // sql driver name registered by pgx stdlib
	Dialect string // sqlx dialect
}

// ParseDSN validates a Postgres DSN and returns driver metadata.
func ParseDSN(dsn string) (Meta, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return Meta{}, fmt.Errorf("dsn is empty")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return Meta{}, fmt.Errorf("parse dsn: %w", err)
	}
	switch strings.ToLower(u.Scheme) {
	case "postgres", "postgresql":
		return Meta{Driver: "pgx", Dialect: "postgres"}, nil
	default:
		return Meta{}, fmt.Errorf("unsupported dsn scheme %q (postgres/postgresql only)", u.Scheme)
	}
}
