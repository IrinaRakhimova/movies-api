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

func CreateGenres(db *sql.DB, g Genre) (Genre, error) {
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
	return g, nil
}

func CountMoviesForGenre(db *sql.DB, genreID int) (int, error) {
	var count int
	row := db.QueryRow("SELECT COUNT(*) FROM movie_genres WHERE genre_id = ?", genreID)

	err := row.Scan(&count)

	return count, err
}

func DeleteGenres(db *sql.DB, id int) error {

	num, err3 := CountMoviesForGenre(db, id)

	if err3 != nil {
		return err3
	}

	if num > 0 {
		genre, err := GetGenreByID(db, id)
		if err != nil {
			return err
		}
		return HasAssociatedMoviesError{
			GenreName: genre.Name,
			Count:     num,
		}
	}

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

func ForceDelete(db *sql.DB, id int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"DELETE FROM movie_genres WHERE genre_id = ?",
		id,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	result, err := tx.Exec(
		"DELETE FROM genres WHERE id = ?",
		id,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		tx.Rollback()
		return err
	}

	if rows == 0 {
		tx.Rollback()
		return ErrNotFound
	}

	return tx.Commit()
}

func UpdateGenres(db *sql.DB, g Genre) (Genre, error) {
	result, err := db.Exec("UPDATE genres SET name = ? WHERE id = ?", g.Name, g.ID)
	if err != nil {
		return Genre{}, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return Genre{}, err
	}

	if rows == 0 {
		return Genre{}, ErrNotFound
	}

	return g, nil
}
