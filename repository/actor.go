package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"movies/model"
)

type ActorRepo struct {
	DB *sql.DB
}

func (r *ActorRepo) GetAllActors(limit int, offset int) ([]model.Actor, error) {
	rows, err := r.DB.Query(`SELECT id, name, birth_date 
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

func (r *ActorRepo) GetActorByID(id int) (model.Actor, error) {
	var actor model.Actor

	err := r.DB.QueryRow(`SELECT id, name, birth_date FROM actors WHERE id = ?`, id).Scan(&actor.ID, &actor.Name, &actor.BirthDate)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Actor{}, ErrNotFound
	}

	if err != nil {
		return model.Actor{}, err
	}

	return actor, nil
}

func (r *ActorRepo) GetActorsByName(name string, limit int, offset int) ([]model.Actor, error) {
	rows, err := r.DB.Query(`SELECT id, name, birth_date 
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

func (r *ActorRepo) CreateActor(actor model.Actor) (model.Actor, error) {
	result, err := r.DB.Exec(`INSERT INTO actors (name, birth_date) VALUES (?,?)`, actor.Name, actor.BirthDate)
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
	actor model.Actor,
	movieIDs *[]int,
) (model.Actor, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return model.Actor{}, err
	}

	defer tx.Rollback()

	result, err := tx.Exec(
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
		return model.Actor{}, ErrNotFound
	}

	if movieIDs != nil {
		_, err = tx.Exec(
			`DELETE FROM movie_actors
			 WHERE actor_id = ?`,
			actor.ID,
		)
		if err != nil {
			return model.Actor{}, err
		}

		for _, movieID := range *movieIDs {
			result, err := tx.Exec(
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
					ErrNotFound,
				)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Actor{}, err
	}

	return actor, nil
}

func (r *ActorRepo) DeleteActor(id int) error {
	result, err := r.DB.Exec(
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
		return ErrNotFound
	}

	return nil
}

func (r *ActorRepo) ForceDeleteActor(id int) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int

	err = tx.QueryRow(
		`SELECT 1
		 FROM actors
		 WHERE id = ?`,
		id,
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`DELETE FROM movie_actors
		 WHERE actor_id = ?`,
		id,
	)
	if err != nil {
		return err
	}

	result, err := tx.Exec(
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
		return ErrNotFound
	}

	return tx.Commit()
}

func (r *ActorRepo) CountActorMovies(actorID int) (int, error) {
	var count int
	err := r.DB.QueryRow(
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

func (r *ActorRepo) CountActors() (int, error) {
	var count int

	err := r.DB.QueryRow(
		`SELECT COUNT(*)
		 FROM actors`,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *ActorRepo) CountActorsByName(
	name string,
) (int, error) {
	var count int

	err := r.DB.QueryRow(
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