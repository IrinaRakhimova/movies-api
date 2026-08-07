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

fucn GetAllActors 
