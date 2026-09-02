package repository

import "movies/apperror"

var ErrNotFound = apperror.ErrNotFound

type HasAssociatedMoviesError = apperror.AssociationError
