package main

import (
	"encoding/json"
	"net/http"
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(genre)
}