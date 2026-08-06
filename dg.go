package main 

import (
    "database/sql"
    "fmt"
    "os"
)


func InitDB(path string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", path)
    if err != nil {
        return nil, err
    }

    schema, err := os.ReadFile("schema.sql")
    if err != nil {
        return nil, fmt.Errorf("reading schema: %w", err)
    }

	// uses Exec instead of Query as CRETAE TABLE returns nothing 

    if _, err := db.Exec(string(schema)); err != nil {
        return nil, fmt.Errorf("applying schema: %w", err)
    }

    return db, nil
}