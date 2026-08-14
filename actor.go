package main

import (
	"database/sql"
	"errors"
	"fmt"
)

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}
type CreateActorRequest struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type UpdateActorRequest struct {
	ID        *int    `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	BirthDate *string `json:"birthDate,omitempty"`
	MovieIDs  *[]int  `json:"movieIds,omitempty"`
}

type ActorRepo struct {
	DB *sql.DB
}

func (r *ActorRepo) GetAllActors() ([]Actor, error) {
	rows, err := r.DB.Query("SELECT id, name, birth_date FROM actors ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actors := []Actor{}

	for rows.Next() {
		var actor Actor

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

func (r *ActorRepo) GetActorById(id int) (Actor, error) {
	var actor Actor

	err := r.DB.QueryRow(`SELECT id, name, birth_date FROM actors WHERE id = ?`, id).Scan(&actor.ID, &actor.Name, &actor.BirthDate)

	if errors.Is(err, sql.ErrNoRows) {
		return Actor{}, ErrNotFound 
	}

	if err != nil {
		return Actor{}, err
	}

	return actor, nil
}

func (r *ActorRepo)GetActorsByName(name string) ([]Actor, error) {
	rows, err := r.DB.Query(`SELECT id, name, birth_date FROM actors WHERE name LIKE ? COLLATE NOCASE`, "%"+name+"%")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	actors := []Actor{}

	for rows.Next() {
		var actor Actor

		if err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		); err != nil {
			return nil, err
		}

		actors = append(actors, actor)
	}
	return actors, nil
}

func (r *ActorRepo) CreateActor(actor Actor) (Actor, error) {
	result, err := r.DB.Exec(`INSERT INTO actors (name, birth_date) VALUES (?,?)`, actor.Name, actor.BirthDate)
	if err != nil {
		return Actor{}, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return Actor{}, err
	}

	actor.ID = int(id)
	return actor, nil
}

func (r *ActorRepo) UpdateActor(actor Actor) (Actor, error) {
	result, err := r.DB.Exec(`UPDATE actors SET name = ?, birth_date = ? WHERE id = ?`, actor.Name, actor.BirthDate, actor.ID)
	if err != nil {
		return Actor{}, err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return Actor{}, err
	}

	if rowsAffected == 0 {
		return Actor{}, err
	}
	return actor, nil
}

func (r *ActorRepo) ReplaceActorMovies(actorID int, movieIDs []int) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRow(`SELECT 1 FROM actors Where id = ?`, actorID).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM movie_actors WHERE actor_id = ?", actorID)
	if err != nil {
		return err
	}

	for _, movieID := range movieIDs {
		result, err := tx.Exec(`INSERT INTO movie_actors (movie_id, actor_id) SELECT id, ? FROM movies WHERE id = ?`, actorID, movieID)
	
		if err != nil {
			return err
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return err
		}

		if rowsAffected == 0 {
			return fmt.Errorf("movie %d: %w", movieID, ErrNotFound)
		}
	} 
	return tx.Commit()	
}

func (r *ActorRepo) CountMoviesForActor(actorID int) (int, error) {
	var count int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM movie_actors WHERE actor_id = ?`, actorID).Scan(&count)

	return count, err
}

func (r *ActorRepo) DeleteActor(id int) error {
	count, err := r.CountMoviesForActor(id)
	if err != nil {
			return err
	}

	if count > 0 {
		return fmt.Errorf("error")
	}

	result, err := r.DB.Exec("DELETE FROM actors WHERE id = ?", id)
	if err != nil {
			return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("error")
	}

	return nil
}


