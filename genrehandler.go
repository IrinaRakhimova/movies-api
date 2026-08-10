package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type GenreHandler struct {
	gnrRepo *GenreRepo
}

func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	genres, err := h.gnrRepo.GetAllGenres()
	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(genres)
}

func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var genre Genre

	err := json.NewDecoder(r.Body).Decode(&genre)
	if err != nil {
		handleError(w, err)
		return
	}

	if genre.Name == "" {
		http.Error(w, "genre name cannot be blank", http.StatusBadRequest)
		return
	}

	genre, err = h.gnrRepo.CreateGenre(genre)
	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(genre)
}

func (h *GenreHandler) GetByID(w http.ResponseWriter, r *http.Request) {

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id number", http.StatusBadRequest)
		return
	}

	genre, err := h.gnrRepo.GetGenreByID(id)
	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(genre)
}

func (h *GenreHandler) Delete(w http.ResponseWriter, r *http.Request) {

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id number", http.StatusBadRequest)
		return
	}

	if r.URL.Query().Get("force") == "true" {

		err := h.gnrRepo.ForceDelete(id)

		if err != nil {
			handleError(w, err)
			return
		}
	} else {
		err := h.gnrRepo.DeleteGenre(id)
		if err != nil {
			handleError(w, err)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
