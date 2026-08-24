package handler

import (
	"errors"
	"movies/model"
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

func (h *ActorHandler) GetAllActorsHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var actors []model.Actor
	var err error

	if name != "" {
		actors, err = h.Service.GetActorsByNameService(name)
	} else {
		actors, err = h.Service.GetAllActorsService()
	}

	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, actors)

}

func (h *ActorHandler) GetActorByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorID(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return

	}

	actor, err := h.Service.GetActorByIdService(id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) GetActorsByNameHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		http.Error(w, "query parameter 'name' is required", http.StatusBadRequest)
		return
	}

	actors, err := h.Service.GetActorsByNameService(name)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actors)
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