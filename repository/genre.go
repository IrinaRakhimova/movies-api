package repository

import (
	"context"
	"database/sql"
	"errors"

	"movies/apperror"
	"movies/model"
)

type GenreRepo struct {
	DB *sql.DB
}

func (r *GenreRepo) GetGenreByID(ctx context.Context, id int) (model.Genre, error) {
	var g model.Genre
	err := r.DB.QueryRowContext(ctx, "SELECT id, name FROM genres WHERE id = ?", id).Scan(&g.ID, &g.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Genre{}, apperror.ErrNotFound
	}
	if err != nil {
		return model.Genre{}, err
	}
	return g, nil
}

func (r *GenreRepo) GetAllGenres(ctx context.Context, limit int, offset int) ([]model.Genre, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id, name FROM genres ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	genres := []model.Genre{}
	for rows.Next() {
		var g model.Genre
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

func (r *GenreRepo) CreateGenre(ctx context.Context, g model.Genre) (model.Genre, error) {
	result, err := r.DB.ExecContext(ctx, "INSERT INTO genres (name) VALUES (?)", g.Name)
	if err != nil {
		return model.Genre{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.Genre{}, err
	}
	g.ID = int(id)
	return g, nil
}

func (r *GenreRepo) CountMoviesForGenre(ctx context.Context, genreID int) (int, error) {
	var count int
	err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM movie_genres WHERE genre_id = ?", genreID).Scan(&count)
	return count, err
}

func (r *GenreRepo) DeleteGenre(ctx context.Context, id int) error {
	result, err := r.DB.ExecContext(ctx, "DELETE FROM genres WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *GenreRepo) CountGenres(ctx context.Context) (int, error) {
	var count int
	err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM genres").Scan(&count)
	return count, err
}

func (r *GenreRepo) ForceDelete(ctx context.Context, id int) error {
	// ON DELETE CASCADE automatically removes junction rows in movie_genres
	result, err := r.DB.ExecContext(ctx, "DELETE FROM genres WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *GenreRepo) UpdateGenre(ctx context.Context, g model.Genre) (model.Genre, error) {
	result, err := r.DB.ExecContext(ctx, "UPDATE genres SET name = ? WHERE id = ?", g.Name, g.ID)
	if err != nil {
		return model.Genre{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return model.Genre{}, err
	}
	if rows == 0 {
		return model.Genre{}, apperror.ErrNotFound
	}
	return g, nil
}
