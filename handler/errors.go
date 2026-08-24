package handler

import (
	"errors"
	"movies/repository"
	"movies/service"
	"net/http"
)

func handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if errors.Is(err, service.ErrInvalidInput) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var associatedErr repository.HasAssociatedMoviesError

	if errors.As(err, &associatedErr) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var actorRelationshipErr service.ActorHasMoviesError

	if errors.As(err, &actorRelationshipErr) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Error(
		w,
		"internal server error",
		http.StatusInternalServerError,
	)

}
