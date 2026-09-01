package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"movies/model"
)

type MovieRepo struct {
	DB *sql.DB
}

func NewMovieRepo(db *sql.DB) *MovieRepo {
	return &MovieRepo{DB: db}
}

func (r *MovieRepo) GenreExists(ctx context.Context, id int) (bool, error) {
	var exists int
	err := r.DB.QueryRowContext(ctx, "SELECT 1 FROM genres WHERE id = ?", id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *MovieRepo) ActorExists(ctx context.Context, id int) (bool, error) {
	var exists int
	err := r.DB.QueryRowContext(ctx, "SELECT 1 FROM actors WHERE id = ?", id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *MovieRepo) Create(ctx context.Context, m *model.Movie) (int64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		"INSERT INTO movies (title, release_year, duration) VALUES (?, ?, ?)",
		m.Title, m.ReleaseYear, m.Duration,
	)
	if err != nil {
		return 0, err
	}

	movieID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, gID := range m.GenreIDs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO movie_genres (movie_id, genre_id) VALUES (?, ?)", movieID, gID); err != nil {
			return 0, err
		}
	}

	for _, aID := range m.ActorIDs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO movie_actors (movie_id, actor_id) VALUES (?, ?)", movieID, aID); err != nil {
			return 0, err
		}
	}

	return movieID, tx.Commit()
}

func (r *MovieRepo) GetByID(ctx context.Context, id int64) (*model.MovieResponse, error) {
	var resp model.MovieResponse
	err := r.DB.QueryRowContext(ctx, "SELECT id, title, release_year, duration FROM movies WHERE id = ?", id).
		Scan(&resp.ID, &resp.Title, &resp.ReleaseYear, &resp.Duration)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	resp.Genres, err = r.GetGenresByMovieID(ctx, id)
	if err != nil {
		return nil, err
	}

	resp.Actors, err = r.GetActorsByMovieID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (r *MovieRepo) List(ctx context.Context, genreID, actorID, year int64, searchTitle string, page, size int) ([]model.MovieResponse, int, error) {
	var whereClauses []string
	var args []interface{}

	if genreID > 0 {
		whereClauses = append(whereClauses, "m.id IN (SELECT movie_id FROM movie_genres WHERE genre_id = ?)")
		args = append(args, genreID)
	}
	if actorID > 0 {
		whereClauses = append(whereClauses, "m.id IN (SELECT movie_id FROM movie_actors WHERE actor_id = ?)")
		args = append(args, actorID)
	}
	if year > 0 {
		whereClauses = append(whereClauses, "m.release_year = ?")
		args = append(args, year)
	}
	if searchTitle != "" {
		whereClauses = append(whereClauses, "LOWER(m.title) LIKE ?")
		args = append(args, "%"+strings.ToLower(searchTitle)+"%")
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM movies m" + whereSQL
	var totalItems int
	if err := r.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return nil, 0, err
	}

	dataQuery := "SELECT m.id, m.title, m.release_year, m.duration FROM movies m" + whereSQL + " ORDER BY m.id ASC LIMIT ? OFFSET ?"
	argsWithLimit := append(args, size, page*size)

	rows, err := r.DB.QueryContext(ctx, dataQuery, argsWithLimit...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var movies []model.MovieResponse
	for rows.Next() {
		var m model.MovieResponse
		if err := rows.Scan(&m.ID, &m.Title, &m.ReleaseYear, &m.Duration); err != nil {
			return nil, 0, err
		}
		movies = append(movies, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}

	for i := range movies {
		genres, err := r.GetGenresByMovieID(ctx, int64(movies[i].ID))
		if err != nil {
			return nil, 0, err
		}
		actors, err := r.GetActorsByMovieID(ctx, int64(movies[i].ID))
		if err != nil {
			return nil, 0, err
		}
		movies[i].Genres = genres
		movies[i].Actors = actors
	}

	return movies, totalItems, nil
}

func (r *MovieRepo) GetGenresByMovieID(ctx context.Context, movieID int64) ([]model.Genre, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT g.id, g.name
		FROM genres g
		JOIN movie_genres mg ON g.id = mg.genre_id
		WHERE mg.movie_id = ?`, movieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	genres := []model.Genre{}
	for rows.Next() {
		var genre model.Genre
		if err := rows.Scan(&genre.ID, &genre.Name); err != nil {
			return nil, err
		}
		genres = append(genres, genre)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return genres, nil
}

func (r *MovieRepo) Update(ctx context.Context, id int64, input *model.UpdateMovieInput) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var sets []string
	var args []interface{}

	if input.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *input.Title)
	}
	if input.ReleaseYear != nil {
		sets = append(sets, "release_year = ?")
		args = append(args, *input.ReleaseYear)
	}
	if input.Duration != nil {
		sets = append(sets, "duration = ?")
		args = append(args, *input.Duration)
	}

	if len(sets) > 0 {
		args = append(args, id)
		query := fmt.Sprintf("UPDATE movies SET %s WHERE id = ?", strings.Join(sets, ", "))
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	if input.GenreIDs != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM movie_genres WHERE movie_id = ?", id); err != nil {
			return err
		}
		for _, gID := range *input.GenreIDs {
			if _, err := tx.ExecContext(ctx, "INSERT INTO movie_genres (movie_id, genre_id) VALUES (?, ?)", id, gID); err != nil {
				return err
			}
		}
	}

	if input.ActorIDs != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM movie_actors WHERE movie_id = ?", id); err != nil {
			return err
		}
		for _, aID := range *input.ActorIDs {
			if _, err := tx.ExecContext(ctx, "INSERT INTO movie_actors (movie_id, actor_id) VALUES (?, ?)", id, aID); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (r *MovieRepo) Delete(ctx context.Context, id int64) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM movie_genres WHERE movie_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM movie_actors WHERE movie_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM movies WHERE id = ?", id); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *MovieRepo) GetActorsByMovieID(ctx context.Context, movieID int64) ([]model.Actor, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT a.id, a.name, a.birth_date
		FROM actors a
		JOIN movie_actors ma ON a.id = ma.actor_id
		WHERE ma.movie_id = ?`, movieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actors := []model.Actor{}
	for rows.Next() {
		var a model.Actor
		if err := rows.Scan(&a.ID, &a.Name, &a.BirthDate); err != nil {
			return nil, err
		}
		actors = append(actors, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return actors, nil
}
