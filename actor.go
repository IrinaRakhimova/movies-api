package main

import (
	"database/sql"
	"errors"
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


