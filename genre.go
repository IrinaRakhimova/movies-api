package main

import "database/sql"

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func GetGenreByID(db *sql.DB, id int) (Genre, error) {
    var g Genre

    row := db.QueryRow("SELECT id, name FROM genres WHERE id = ?", id)
    err := row.Scan(&g.ID, &g.Name)
    if err != nil {
        return Genre{}, err
    }

    return g, nil
}