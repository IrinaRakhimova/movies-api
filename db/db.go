package db

import (
	"database/sql"
	"fmt"
	"os"
)

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	schema, err := os.ReadFile("db/schema.sql")
	if err != nil {
		return nil, fmt.Errorf("reading schema: %w", err)
	}

	// uses Exec instead of Query as CRETAE TABLE returns nothing

	if _, err := db.Exec(string(schema)); err != nil {
		return nil, fmt.Errorf("applying schema: %w", err)
	}

	return db, nil
}

func SeedDB(db *sql.DB) error {
	seed, err := os.ReadFile("db/seed.sql")
	if err != nil {
		return fmt.Errorf("reading seed data: %w", err)
	}

	if _, err := db.Exec(string(seed)); err != nil {
		return fmt.Errorf("applying seed data: %w", err)
	}

	return nil
}
