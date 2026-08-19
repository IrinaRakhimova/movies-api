package repository

import (
	"database/sql"
	"errors"
)

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GenreRepo struct {
	DB *sql.DB
}

func (r *GenreRepo) GetGenreByID(id int) (Genre, error) {
	var g Genre

	row := r.DB.QueryRow("SELECT id, name FROM genres WHERE id = ?", id)
	err := row.Scan(&g.ID, &g.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return Genre{}, ErrNotFound
	}
	if err != nil {
		return Genre{}, err
	}

	return g, nil
}

func (r *GenreRepo) GetAllGenres(limit int, offset int) ([]Genre, error) {
	rows, err := r.DB.Query(
		"SELECT id, name FROM genres ORDER by id LIMIT ? OFFSET ?",
		limit,
		offset,
	)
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

func (r *GenreRepo) CreateGenre(g Genre) (Genre, error) {
	result, err := r.DB.Exec("INSERT INTO genres (name)VALUES (?)", g.Name)
	if err != nil {
		return Genre{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Genre{}, err
	}

	g.ID = int(id)

	return g, nil
}

func (r *GenreRepo) CountMoviesForGenre(genreID int) (int, error) {
	var count int
	row := r.DB.QueryRow("SELECT COUNT(*) FROM movie_genres WHERE genre_id = ?", genreID)

	err := row.Scan(&count)

	return count, err
}

func (r *GenreRepo) DeleteGenre(id int) error {

	num, err3 := r.CountMoviesForGenre(id)

	if err3 != nil {
		return err3
	}

	if num > 0 {
		genre, err := r.GetGenreByID(id)
		if err != nil {
			return err
		}
		return HasAssociatedMoviesError{
			GenreName: genre.Name,
			Count:     num,
		}
	}

	result, err := r.DB.Exec("DELETE FROM genres WHERE id = ?", id)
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

func (r *GenreRepo) CountGenres() (int, error) {
	var count int
	row := r.DB.QueryRow("SELECT COUNT(*) FROM genres")

	err := row.Scan(&count)

	return count, err
}

func (r *GenreRepo) ForceDelete(id int) error {
	tx, err := r.DB.Begin()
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

func (r *GenreRepo) UpdateGenre(g Genre) (Genre, error) {
	result, err := r.DB.Exec("UPDATE genres SET name = ? WHERE id = ?", g.Name, g.ID)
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
