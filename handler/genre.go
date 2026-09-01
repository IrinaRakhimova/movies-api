package handler

import (
	"encoding/json"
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

func pagination(r *http.Request) (int, int, int) {
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("size")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 0 {
		page = 0
	}

	if limit < 1 {
		limit = 5
	}

	offset := page * limit

	return page, limit, offset
}

func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	var output Output

	page, limit, offset := pagination(r)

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

	err := json.NewDecoder(r.Body).Decode(&genre)
	if err != nil {
		handleError(w, err)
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

	err = json.NewDecoder(r.Body).Decode(&genre)
	if err != nil {
		handleError(w, err)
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
