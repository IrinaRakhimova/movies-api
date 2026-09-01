package service

import "movies/apperror"

var ErrInvalidInput = apperror.ErrInvalidInput

type ActorHasMoviesError = apperror.AssociationError
