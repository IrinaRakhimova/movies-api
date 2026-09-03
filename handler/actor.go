package handler

import (
	"errors"
	"movies/model"
	"movies/service"
	"net/http"
	"strconv"

	"movies/helper"
)

type ActorHandler struct {
	Service *service.ActorService
}

func (h *ActorHandler) GetActorsHandler(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r)
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	name := r.URL.Query().Get("name")

	var result model.ActorPage

	if name != "" {
		result, err = h.Service.GetActorsByNameService(r.Context(), name, page, size)
	} else {
		result, err = h.Service.GetAllActorsService(r.Context(),
			page,
			size,
		)
	}

	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, result)
}

func (h *ActorHandler) GetActorByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorID(r)
	if err != nil {
		handleInvalidID(w, "actor")
		return

	}

	actor, err := h.Service.GetActorByIDService(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) CreateActorHandler(w http.ResponseWriter, r *http.Request) {
	var request model.CreateActorInput

	if err := helper.DecodeJSON(r, &request); err != nil {
		handleBadRequest(w, err)
		return
	}

	actor, err := h.Service.CreateActorService(r.Context(), request)
	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, actor)
}

func (h *ActorHandler) UpdateActorHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorID(r)
	if err != nil {
		handleInvalidID(w, "actor")
		return

	}

	var request model.UpdateActorInput

	if err := helper.DecodeJSON(r, &request); err != nil {
		handleBadRequest(w, err)
		return
	}

	actor, err := h.Service.UpdateActorService(r.Context(), id, request)

	if err != nil {
		handleError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) DeleteActorHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseActorID(r)
	if err != nil {
		handleInvalidID(w, "actor")
		return
	}

	force, err := parseForce(r)
	if err != nil {
		handleBadRequest(w, err)
		return
	}

	if err := h.Service.DeleteActorService(r.Context(), id, force); err != nil {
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
