package service

import (
	"errors"
	"fmt"
)

var ErrInvalidInput = errors.New("invalid input")

type ActorHasMoviesError struct {
	ActorName string
	Count     int
}

func (e ActorHasMoviesError) Error() string {
	return fmt.Sprintf(
		"cannot delete actor %q because they are associated with %d movies",
		e.ActorName,
		e.Count,
	)
}