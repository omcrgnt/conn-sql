package connsql

import (
	"fmt"
	"strings"
)

// Query binds a stable metric label to SQL text.
type Query struct {
	name string
	sql  string
}

// Q creates a query with a low-cardinality metric name and SQL body.
func Q(name, sql string) Query {
	return Query{
		name: strings.TrimSpace(name),
		sql:  strings.TrimSpace(sql),
	}
}

// Name returns the metric label for this query.
func (q Query) Name() string {
	return q.name
}

// String returns the SQL text.
func (q Query) String() string {
	return q.sql
}

func (q Query) validate() error {
	if q.sql == "" {
		return fmt.Errorf("connsql: query sql is required")
	}
	return nil
}
