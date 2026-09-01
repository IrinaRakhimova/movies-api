package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"movies/model"
	"movies/service"
)

type MovieHandler struct {
	Service *service.MovieService
}

func (h *MovieHandler) ListMoviesHandler(w http.ResponseWriter, r *http.Request) {
	genreID, err := parseOptionalPositiveInt64(r, "genre")
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	actorID, err := parseOptionalPositiveInt64(r, "actor")
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	year, err := parseOptionalPositiveInt64(r, "year")
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	page, size, err := parsePagination(r)
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	res, err := h.Service.ListMovies(r.Context(), genreID, actorID, year, "", page, size)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *MovieHandler) CreateMovieHandler(w http.ResponseWriter, r *http.Request) {
	var m model.Movie
	if err := decodeJSON(r, &m); err != nil {
		handleBadRequest(w, err)
		return
	}

	created, err := h.Service.CreateMovie(r.Context(), &m)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *MovieHandler) GetMovieByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		handleInvalidID(w, "movie")
		return
	}

	movie, err := h.Service.GetMovie(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, movie)
}

func (h *MovieHandler) UpdateMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		handleInvalidID(w, "movie")
		return
	}

	var input model.UpdateMovieInput
	if err := decodeJSON(r, &input); err != nil {
		handleBadRequest(w, err)
		return
	}

	updated, err := h.Service.UpdateMovie(r.Context(), id, &input)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *MovieHandler) DeleteMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		handleInvalidID(w, "movie")
		return
	}

	if err := h.Service.DeleteMovie(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *MovieHandler) SearchMoviesHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSpace(r.URL.Query().Get("title"))
	if title == "" {
		handleBadRequest(w, errors.New("title cannot be blank"))
		return
	}

	res, err := h.Service.ListMovies(r.Context(), 0, 0, 0, title, 0, 50)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res.Data)
}

func (h *MovieHandler) GetMovieActorsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		handleInvalidID(w, "movie")
		return
	}

	actors, err := h.Service.GetActorsByMovieID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, actors)
}
