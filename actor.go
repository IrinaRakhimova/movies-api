package main

import (
	"database/sql"
	"fmt"
)

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type ActorRepo struct {
	DB *sql.DB
}

func (r *ActorRepo) GetAllActors() ([]string, error) {
	rows, err := r.DB.Query("SELECT username FROM actors")
	if err != nil {
		return nil, fmt.Errorf("error")
	}
	defer rows.Close()
	
	var usernames []string

	for rows.Next() {
		var name string

		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("error")
		}
		usernames = append(usernames, name)
	}
return usernames, nil

}
