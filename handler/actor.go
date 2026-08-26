package handler

import (
	"errors"
	"movies/service"
	"net/http"
	"strconv"
)

type ActorHandler struct {
	Service *service.ActorService
}

type createActorRequest struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type updateActorRequest struct {
	ID        *int    `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	BirthDate *string `json:"birthDate,omitempty"`
	MovieIDs  *[]int  `json:"movieIds,omitempty"`
}

func (h *ActorHandler) GetActorsHandler(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	name := r.URL.Query().Get("name")

	var result service.ActorPage

	if name != "" {
		result, err = h.Service.GetActorsByNameService(
			name,
			page,
			size,
		)
	} else {
		result, err = h.Service.GetAllActorsService(
			page,
			size,
		)
	}

	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *ActorHandler) GetActorByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorID(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return

	}

	actor, err := h.Service.GetActorByIDService(id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) CreateActorHandler(w http.ResponseWriter, r *http.Request) {
	var request createActorRequest

	if err := decodeJSON(r, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.CreateActorService(service.CreateActorInput{
		Name:      request.Name,
		BirthDate: request.BirthDate,
	})
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, actor)
}

func (h *ActorHandler) UpdateActorHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorID(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return

	}

	var request updateActorRequest

	if err := decodeJSON(r, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.UpdateActorService(id, service.UpdateActorInput{
		ID:        request.ID,
		Name:      request.Name,
		BirthDate: request.BirthDate,
		MovieIDs:  request.MovieIDs,
	})

	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) DeleteActorHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseActorID(r)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	force, err := parseForce(r)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	if err := h.Service.DeleteActorService(
		id,
		force,
	); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseActorID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid actor id")
	}

	return id, nil
}