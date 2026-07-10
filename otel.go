package connsql

import (
	"github.com/XSAM/otelsql"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func otelOptions(label string) []otelsql.Option {
	opts := []otelsql.Option{
		otelsql.WithAttributes(semconv.DBSystemPostgreSQL),
	}
	if label != "" {
		opts = append(opts, otelsql.WithAttributes(semconv.DBName(label)))
	}
	return opts
}
