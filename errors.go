package main

import (
	"errors"
)

var (
    ErrNotFound            = errors.New("resource not found")
    ErrHasAssociatedMovies = errors.New("cannot delete: has associated movies")
)