package connsql_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	connsql "github.com/omcrgnt/conn-sql"
	"github.com/vinovest/sqlx"
)

func TestIsNotFound(t *testing.T) {
	if !connsql.IsNotFound(connsql.ErrNoRows) {
		t.Fatal("expected not found")
	}
	if connsql.IsNotFound(errors.New("other")) {
		t.Fatal("unexpected not found")
	}
}

func TestGetOne_noRows(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mockDB.Close() })

	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"v"}))

	db := connsql.NewTestDB(sqlx.NewDb(mockDB, "postgres"))
	var v int
	err = db.GetOne(context.Background(), connsql.Q("one", "SELECT 1"), &v)
	if !connsql.IsNotFound(err) {
		t.Fatalf("got %v", err)
	}
}

func TestGetOne_multipleRows(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mockDB.Close() })

	mock.ExpectQuery("SELECT 1").
		WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(1).AddRow(2))

	db := connsql.NewTestDB(sqlx.NewDb(mockDB, "postgres"))
	var v int
	err = db.GetOne(context.Background(), connsql.Q("one", "SELECT 1"), &v)
	if !errors.Is(err, connsql.ErrMultipleRows) {
		t.Fatalf("got %v", err)
	}
}

func TestExecOne_rollbackOnMultiple(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mockDB.Close() })

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectRollback()

	db := connsql.NewTestDB(sqlx.NewDb(mockDB, "postgres"))
	err = db.ExecOne(context.Background(), connsql.Q("activate", "UPDATE users SET status = $1"), "active")
	if !errors.Is(err, connsql.ErrMultipleRows) {
		t.Fatalf("got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestWithTransaction_nestedReusesTx(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mockDB.Close() })

	mock.ExpectBegin()
	mock.ExpectExec("INSERT").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	db := connsql.NewTestDB(sqlx.NewDb(mockDB, "postgres"))
	calls := 0
	err = db.WithTransaction(context.Background(), func(ctx context.Context) error {
		calls++
		return db.WithTransaction(ctx, func(ctx context.Context) error {
			calls++
			if err := db.Exec(ctx, connsql.Q("a", "INSERT INTO a VALUES (1)")); err != nil {
				return err
			}
			return db.Exec(ctx, connsql.Q("b", "INSERT INTO b VALUES (1)"))
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestWithinTransaction_implementsPort(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mockDB.Close() })

	mock.ExpectBegin()
	mock.ExpectCommit()

	db := connsql.NewTestDB(sqlx.NewDb(mockDB, "postgres"))
	err = db.WithinTransaction(context.Background(), func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
}
