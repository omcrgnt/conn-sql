package connsql

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrNoRows is returned when exactly one row was expected but none were found.
	ErrNoRows = sql.ErrNoRows

	// ErrMultipleRows is returned when exactly one row was expected but more were found.
	ErrMultipleRows = errors.New("connsql: expected exactly one row")
)

// IsNotFound reports whether err is [ErrNoRows].
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNoRows)
}

func mapGetOneErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoRows
	}
	msg := err.Error()
	if strings.Contains(msg, "expected 1 row") || strings.Contains(msg, "multiple rows") {
		return ErrMultipleRows
	}
	return err
}

func mapRowsAffected(n int64, err error) error {
	if err != nil {
		return err
	}
	switch n {
	case 0:
		return ErrNoRows
	case 1:
		return nil
	default:
		return ErrMultipleRows
	}
}

func rowsAffected(res sql.Result) (int64, error) {
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("connsql: rows affected: %w", err)
	}
	return n, nil
}
