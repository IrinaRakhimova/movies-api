package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"movies/apperror"
	"movies/model"
)

type ActorRepo struct {
	DB *sql.DB
}

func (r *ActorRepo) GetAllActors(ctx context.Context, limit int, offset int) ([]model.Actor, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, name, birth_date
	FROM actors
	ORDER BY id
	LIMIT ? OFFSET ?`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actors := []model.Actor{}

	for rows.Next() {
		var actor model.Actor

		if err := rows.Scan(&actor.ID, &actor.Name, &actor.BirthDate); err != nil {
			return nil, err
		}
		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return actors, nil
}

func (r *ActorRepo) GetActorByID(ctx context.Context, id int) (model.Actor, error) {
	var actor model.Actor

	err := r.DB.QueryRowContext(ctx, `SELECT id, name, birth_date FROM actors WHERE id = ?`, id).Scan(&actor.ID, &actor.Name, &actor.BirthDate)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Actor{}, apperror.ErrNotFound
	}

	if err != nil {
		return model.Actor{}, err
	}

	return actor, nil
}

func (r *ActorRepo) GetActorsByName(ctx context.Context, name string, limit int, offset int) ([]model.Actor, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, name, birth_date
	FROM actors
	WHERE name LIKE ?
	ORDER BY id
	LIMIT ? OFFSET ?`,
		"%"+name+"%",
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actors := []model.Actor{}

	for rows.Next() {
		var actor model.Actor

		if err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		); err != nil {
			return nil, err
		}

		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actors, nil
}

func (r *ActorRepo) CreateActor(ctx context.Context, actor model.Actor) (model.Actor, error) {
	result, err := r.DB.ExecContext(ctx, `INSERT INTO actors (name, birth_date) VALUES (?,?)`, actor.Name, actor.BirthDate)
	if err != nil {
		return model.Actor{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Actor{}, err
	}

	actor.ID = int(id)
	return actor, nil
}

func (r *ActorRepo) UpdateActorWithMovies(
	ctx context.Context,
	actor model.Actor,
	movieIDs *[]int,
) (model.Actor, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Actor{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		`UPDATE actors
		 SET name = ?, birth_date = ?
		 WHERE id = ?`,
		actor.Name,
		actor.BirthDate,
		actor.ID,
	)
	if err != nil {
		return model.Actor{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return model.Actor{}, err
	}

	if rowsAffected == 0 {
		return model.Actor{}, apperror.ErrNotFound
	}

	if movieIDs != nil {
		_, err = tx.ExecContext(ctx,
			`DELETE FROM movie_actors
			 WHERE actor_id = ?`,
			actor.ID,
		)
		if err != nil {
			return model.Actor{}, err
		}

		for _, movieID := range *movieIDs {
			result, err := tx.ExecContext(ctx,
				`INSERT INTO movie_actors (movie_id, actor_id)
				 SELECT id, ?
				 FROM movies
				 WHERE id = ?`,
				actor.ID,
				movieID,
			)
			if err != nil {
				return model.Actor{}, err
			}

			rowsAffected, err := result.RowsAffected()
			if err != nil {
				return model.Actor{}, err
			}

			if rowsAffected == 0 {
				return model.Actor{}, fmt.Errorf(
					"movie %d: %w",
					movieID,
					apperror.ErrNotFound,
				)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Actor{}, err
	}

	return actor, nil
}

func (r *ActorRepo) DeleteActor(ctx context.Context, id int) error {
	result, err := r.DB.ExecContext(ctx,
		`DELETE FROM actors
		 WHERE id = ?`,
		id,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperror.ErrNotFound
	}

	return nil
}

func (r *ActorRepo) ForceDeleteActor(ctx context.Context, id int) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRowContext(ctx,
		`SELECT 1
		 FROM actors
		 WHERE id = ?`,
		id,
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return apperror.ErrNotFound
	}

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		`DELETE FROM movie_actors
		 WHERE actor_id = ?`,
		id,
	)
	if err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx,
		`DELETE FROM actors
		 WHERE id = ?`,
		id,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperror.ErrNotFound
	}

	return tx.Commit()
}

func (r *ActorRepo) CountActorMovies(ctx context.Context, actorID int) (int, error) {
	var count int
	err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*)
		FROM movie_actors
		WHERE actor_id = ?`,
		actorID,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *ActorRepo) CountActors(ctx context.Context) (int, error) {
	var count int
	err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*)
		 FROM actors`,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *ActorRepo) CountActorsByName(ctx context.Context, name string) (int, error) {
	var count int
	err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*)
		 FROM actors
		 WHERE name LIKE ?`,
		"%"+name+"%",
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}
