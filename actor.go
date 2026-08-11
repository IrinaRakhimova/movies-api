package main

import (
	"database/sql"
)

type Actor struct {
	ID        int    `json:"id"`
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
