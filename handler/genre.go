package handler

import (
	"encoding/json"
	"fmt"
	"movies/model"
	"movies/service"
	"net/http"
	"strconv"
)

type GenreHandler struct {
	GnrRepo *service.GenreService
}

type Output struct {
	Data  []model.Genre `json:"data"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
	Total int           `json:"total"`
}

func pagination(r *http.Request) (int, int, int, error) {
	page := 0
	limit := 5

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		parsedPage, err := strconv.Atoi(pageStr)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("page must be an integer")
		}
		page = parsedPage
	}

	if limitStr := r.URL.Query().Get("size"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("size must be an integer")
		}
		limit = parsedLimit
	}

	if page < 0 {
		return 0, 0, 0, fmt.Errorf("page cannot be negative")
	}

	if limit < 1 || limit > 100 {
		return 0, 0, 0, fmt.Errorf("size must be between 1 and 100")
	}

	offset := page * limit

	return page, limit, offset, nil
}

func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	var output Output

	page, limit, offset, err := pagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	genres, err := h.GnrRepo.GetAllGenres(limit, offset)
	if err != nil {
		handleError(w, err)
		return
	}

	output.Data = genres
	output.Page = page
	output.Size = limit
	output.Total, err = h.GnrRepo.CountGenres()
	if err != nil {
		handleError(w, err)
		return
	}
	json.NewEncoder(w).Encode(output)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

}

func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var genre model.Genre

	err := decodeJSON(r, &genre)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if genre.Name == "" {
		http.Error(w, "genre name cannot be blank", http.StatusBadRequest)
		return
	}

	genre, err = h.GnrRepo.CreateGenre(genre)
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

	genre, err := h.GnrRepo.GetGenreByID(id)
	if err != nil {
		handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(genre)
}

func (h *GenreHandler) Update(w http.ResponseWriter, r *http.Request) {

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id number", http.StatusBadRequest)
		return
	}

	var genre model.Genre

	err = decodeJSON(r, &genre)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if genre.Name == "" {
		http.Error(w, "genre name cannot be blank", http.StatusBadRequest)
		return
	}

	genre.ID = id

	genre, err = h.GnrRepo.UpdateGenre(genre)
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

		err := h.GnrRepo.ForceDelete(id)

		if err != nil {
			handleError(w, err)
			return
		}
	} else {
		err := h.GnrRepo.DeleteGenre(id)
		if err != nil {
			handleError(w, err)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
