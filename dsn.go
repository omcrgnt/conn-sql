package connsql

import (
	"fmt"
	"net/url"
	"strings"
)

// DSN is a SQL database connection URL.
type DSN string

func (DSN) Usage() string {
	return "SQL connection URL (e.g. postgres://user:pass@host:port/db?sslmode=disable)"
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

// Meta describes how to open a parsed DSN.
type Meta struct {
	Driver  string // database/sql driver name registered by a driver shim
	Dialect string // sqlx dialect
}

// ParseDSN validates a connection URL and returns driver metadata.
// Supported schemes are registered by driver shim packages (import for side effects).
func ParseDSN(dsn string) (Meta, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return Meta{}, fmt.Errorf("dsn is empty")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return Meta{}, fmt.Errorf("parse dsn: %w", err)
	}
	if u.Scheme == "" {
		return Meta{}, fmt.Errorf("dsn scheme is required")
	}

	s, ok := lookupDSNScheme(u.Scheme)
	if !ok {
		return Meta{}, fmt.Errorf(
			"unsupported dsn scheme %q (import a driver shim, e.g. %s)",
			u.Scheme,
			dsnHintPath,
		)
	}
	return Meta{Driver: s.Driver, Dialect: s.Dialect}, nil
}
