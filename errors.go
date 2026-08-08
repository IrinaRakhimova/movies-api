package main

import (
	"errors"
    "fmt"
)

type HasAssociatedMoviesError struct {
	GenreName string
	Count     int
}

var (
	ErrNotFound            = errors.New("resource not found")
)

func (err HasAssociatedMoviesError)  Error() string{
    return fmt.Sprintf(
        "Cannot delete genre %s because it has %d assoociated movies.", 
        err.GenreName,
        err.Count,
    )
}