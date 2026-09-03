package handler

import (
	"errors"
	"movies/model"
	"movies/service"
	"net/http"
	"strconv"

	"movies/helper"
)

type GenreHandler struct {
	Service *service.GenreService
}

func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r)
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	result, err := h.Service.GetAllGenres(r.Context(), page, size)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, result)
}

func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request model.CreateGenreInput

	if err := helper.DecodeJSON(r, &request); err != nil {
		handleBadRequest(w, err)
		return
	}

	genre, err := h.Service.CreateGenre(r.Context(), request)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, genre)
}

func (h *GenreHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseGenreID(r)
	if err != nil {
		handleInvalidID(w, "genre")
		return
	}

	genre, err := h.Service.GetGenreByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, genre)
}

func (h *GenreHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseGenreID(r)
	if err != nil {
		handleInvalidID(w, "genre")
		return
	}

	var request model.UpdateGenreInput

	if err := helper.DecodeJSON(r, &request); err != nil {
		handleBadRequest(w, err)
		return
	}

	genre, err := h.Service.UpdateGenre(r.Context(), id, request)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, genre)
}

func (h *GenreHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseGenreID(r)
	if err != nil {
		handleInvalidID(w, "genre")
		return
	}

	force, err := parseForce(r)
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	if err := h.Service.DeleteGenreService(r.Context(), id, force); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseGenreID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid genre id")
	}

	return id, nil
}
