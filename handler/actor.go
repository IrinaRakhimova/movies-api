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

	var result model.ActorPage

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
	var request model.CreateActorInput

	if err := decodeJSON(r, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.CreateActorService(request)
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

	var request model.UpdateActorInput

	if err := decodeJSON(r, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.UpdateActorService(id, request)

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
