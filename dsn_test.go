package connsql_test

import (
	"testing"

	connsql "github.com/omcrgnt/conn-sql"

	_ "github.com/omcrgnt/conn-sql/postgres"
)

func TestParseDSN_postgres(t *testing.T) {
	meta, err := connsql.ParseDSN("postgres://user:pass@localhost:5432/app?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if meta.Driver != "pgx" || meta.Dialect != "postgres" {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestParseDSN_postgresqlScheme(t *testing.T) {
	_, err := connsql.ParseDSN("postgresql://localhost/db")
	if err != nil {
		t.Fatal(err)
	}
}

func TestParseDSN_rejectsEmpty(t *testing.T) {
	if _, err := connsql.ParseDSN(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseDSN_rejectsUnsupported(t *testing.T) {
	if _, err := connsql.ParseDSN("mysql://localhost/db"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDSNValidate(t *testing.T) {
	if err := (connsql.DSN)("").Validate(); err == nil {
		t.Fatal("expected error")
	}
	if err := (connsql.DSN)("postgres://h/db").Validate(); err != nil {
		t.Fatal(err)
	}
}
