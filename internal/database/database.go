package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

func Connect(dbFile string) (*sqlx.DB, error) {
	db, err := sqlx.Open("sqlite", dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, err
	}

	return db, nil
}
