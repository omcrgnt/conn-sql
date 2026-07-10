package connsql

import "testing"

func TestMustRegisterDSN_emptySchemesPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	MustRegisterDSN(DSNScheme{Driver: "pgx", Dialect: "postgres"})
}

func TestMustRegisterDSN_emptyDriverPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	MustRegisterDSN(DSNScheme{Schemes: []string{"test-empty-driver"}, Dialect: "postgres"})
}

func TestMustRegisterDSN_emptyDialectPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	MustRegisterDSN(DSNScheme{Schemes: []string{"test-empty-dialect"}, Driver: "pgx"})
}

func TestMustRegisterDSN_duplicateSchemePanics(t *testing.T) {
	MustRegisterDSN(DSNScheme{
		Schemes: []string{"test-dup-scheme"},
		Driver:  "pgx",
		Dialect: "postgres",
	})
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	MustRegisterDSN(DSNScheme{
		Schemes: []string{"test-dup-scheme"},
		Driver:  "mysql",
		Dialect: "mysql",
	})
}
