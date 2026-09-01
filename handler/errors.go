package handler

import (
	"errors"
	"movies/apperror"
	"net/http"
)

const (
	internalServerMessage = "internal server error"
)

func writeError(w http.ResponseWriter, status int, message string) {
	http.Error(w, message, status)
}

func handleBadRequest(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, err.Error())
}

func handleInvalidID(w http.ResponseWriter, resource string) {
	writeError(w, http.StatusBadRequest, "invalid "+resource+" id")
}

func handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, apperror.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, apperror.ErrInvalidInput) {
		handleBadRequest(w, err)
		return
	}

	var associationErr apperror.AssociationError
	if errors.As(err, &associationErr) {
		handleBadRequest(w, err)
		return
	}

	writeError(w, http.StatusInternalServerError, internalServerMessage)
}
