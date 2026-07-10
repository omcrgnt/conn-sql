package connsql

import (
	"fmt"
	"strings"
	"sync"
)

// DSNScheme binds URL schemes to database/sql driver and sqlx dialect names.
// Register via driver shim packages (e.g. conn-sql/postgres) in init.
type DSNScheme struct {
	Schemes []string
	Driver  string
	Dialect string
}

var (
	dsnMu       sync.RWMutex
	dsnSchemes  = map[string]DSNScheme{}
	dsnHintPath = "github.com/omcrgnt/conn-sql/postgres"
)

// MustRegisterDSN registers URL schemes for [ParseDSN].
// Panics on empty scheme list, empty scheme/driver/dialect, or duplicate scheme.
func MustRegisterDSN(s DSNScheme) {
	if len(s.Schemes) == 0 {
		panic("connsql: MustRegisterDSN: schemes is empty")
	}
	if strings.TrimSpace(s.Driver) == "" {
		panic("connsql: MustRegisterDSN: driver is empty")
	}
	if strings.TrimSpace(s.Dialect) == "" {
		panic("connsql: MustRegisterDSN: dialect is empty")
	}

	dsnMu.Lock()
	defer dsnMu.Unlock()

	for _, scheme := range s.Schemes {
		key := strings.ToLower(strings.TrimSpace(scheme))
		if key == "" {
			panic("connsql: MustRegisterDSN: scheme is empty")
		}
		if _, exists := dsnSchemes[key]; exists {
			panic(fmt.Sprintf("connsql: MustRegisterDSN: duplicate scheme %q", key))
		}
		dsnSchemes[key] = s
	}
}

func lookupDSNScheme(scheme string) (DSNScheme, bool) {
	dsnMu.RLock()
	defer dsnMu.RUnlock()
	s, ok := dsnSchemes[strings.ToLower(scheme)]
	return s, ok
}
