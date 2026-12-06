package repository

import (
 "database/sql"
 "errors"
 "testing"
)

type missingRow struct{}

func (missingRow) Scan(...any) error { return sql.ErrNoRows }

func TestMissingNote(t *testing.T) {
 _, err := scanNote(missingRow{})
 if !errors.Is(err, ErrNotFound) { t.Fatalf("expected ErrNotFound, got %v", err) }
}

var _ Store = (*Postgres)(nil)
