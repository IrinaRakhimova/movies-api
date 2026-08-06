package main

import (
	"database/sql"
	"fmt"
)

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

func GetAllGenres(db *sql.DB) ([]Genre, error) {
    rows, err := db.Query("SELECT id, name FROM genres")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var genres []Genre
    for rows.Next() {
        var g Genre
        if err := rows.Scan(&g.ID, &g.Name); err != nil {
            return nil, err
        }
        genres = append(genres, g)
    }


    if err := rows.Err(); err != nil {
        return nil, err
    }

    return genres, nil
}

func CreateGenres(db *sql.DB, g Genre) (Genre, error){
	result, err := db.Exec("INSERT INTO genres (name)VALUES (?)", g.Name)
	if err != nil {
		return Genre{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Genre{}, err
	}

	g.ID = int(id)
	fmt.Println(g.ID)
	return g , nil 
}

func DeleateGenres(db *sql.DB, id int) error {
		result, err := db.Exec("DELETE FROM genres WHERE id = ?", id)
		if err != nil {
			return err
		}

		rows, err := result.RowsAffected()

		if err != nil {
			return err
		}

		if rows == 0 {
			return ErrNotFound
		}

		return nil 

}