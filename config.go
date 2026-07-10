package connsql

import (
	"fmt"
	"time"

	common "github.com/omcrgnt/proto/gen/go/common/v1"
)

// PoolConfig tunes the Go sql.DB pool.
type PoolConfig struct {
	MaxOpen     MaxOpenConns
	MaxIdle     MaxIdleConns
	MaxLifetime ConnMaxLifetime
	MaxIdleTime ConnMaxIdleTime
}

// MaxOpenConns is the maximum number of open connections.
type MaxOpenConns int

func (MaxOpenConns) Usage() string { return "Max open connections to the database" }

func (n MaxOpenConns) Validate() error {
	if n < 0 {
		return fmt.Errorf("max open conns must be non-negative")
	}
	return nil
}

// MaxIdleConns is the maximum number of idle connections.
type MaxIdleConns int

func (MaxIdleConns) Usage() string { return "Max idle connections in the pool" }

func (n MaxIdleConns) Validate() error {
	if n < 0 {
		return fmt.Errorf("max idle conns must be non-negative")
	}
	return nil
}

// ConnMaxLifetime is the maximum lifetime of a connection.
type ConnMaxLifetime time.Duration

func (ConnMaxLifetime) Usage() string { return "Max connection lifetime (e.g. 30m)" }

func (c ConnMaxLifetime) Validate() error {
	if c < 0 {
		return fmt.Errorf("conn max lifetime must be non-negative")
	}
	return nil
}

// ConnMaxIdleTime is the maximum idle time before a connection is closed.
type ConnMaxIdleTime time.Duration

func (ConnMaxIdleTime) Usage() string { return "Max connection idle time (e.g. 5m)" }

func (c ConnMaxIdleTime) Validate() error {
	if c < 0 {
		return fmt.Errorf("conn max idle time must be non-negative")
	}
	return nil
}

func (p PoolConfig) withDefaults() PoolConfig {
	out := p
	if out.MaxOpen == 0 {
		out.MaxOpen = 10
	}
	if out.MaxIdle == 0 {
		out.MaxIdle = 5
	}
	if out.MaxLifetime == 0 {
		out.MaxLifetime = ConnMaxLifetime(30 * time.Minute)
	}
	if out.MaxIdleTime == 0 {
		out.MaxIdleTime = ConnMaxIdleTime(5 * time.Minute)
	}
	return out
}

func (p PoolConfig) apply(db interface {
	SetMaxOpenConns(n int)
	SetMaxIdleConns(n int)
	SetConnMaxLifetime(d time.Duration)
	SetConnMaxIdleTime(d time.Duration)
}) {
	db.SetMaxOpenConns(int(p.MaxOpen))
	db.SetMaxIdleConns(int(p.MaxIdle))
	db.SetConnMaxLifetime(time.Duration(p.MaxLifetime))
	db.SetConnMaxIdleTime(time.Duration(p.MaxIdleTime))
}

// Config is the conn-sql spec; ecfg fills before Build.
type Config struct {
	Label common.Label
	DSN   DSN
	Pool  PoolConfig
}
