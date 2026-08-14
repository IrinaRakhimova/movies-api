package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
)

type ActorHandler struct {
	service *ActorService
}

func (h *ActorHandler) GetAllActorsHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var actors []Actor
	var err error

	if name != "" {
		actors, err = h.service.GetActorsByNameService(name)
	} else {
		actors, err = h.service.GetAllActorsService()
	}

	if err != nil {
			handleError(w, err)
			return
		}
	writeJSON(w, http.StatusOK, actors)
	
}

func (h *ActorHandler) GetActorByIdHandler (w http.ResponseWriter, r *http.Request){
	id, err := parseActorId(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return

	}

	actor, err := h.service.GetActorByIdService(id)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) GetActorsByNameHandler (w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		http.Error(w, "query parameter 'name' is required", http.StatusBadRequest)
        return
	}

	actors, err := h.service.GetActorsByNameService(name)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actors)
}

func (h *ActorHandler) CreateActorHandler(w http.ResponseWriter, r *http.Request) {
	var input CreateActorRequest

	if err := decodeJSON(r, &input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.service.CreateActorService(input)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, actor)
}

func (h *ActorHandler) UpdateActorHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorId(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return
	}

	var input UpdateActorRequest

	if err := decodeJSON(r, &input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.service.UpdateActorService(id, input)

	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actor)
}

func (h *ActorHandler) DeleteActorHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseActorId(r)
	if err != nil {
		http.Error(w, "invalid actor id", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteActorService(id); err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return errors.New("request body must contain valid JSON")
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON object")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func parseActorId(r *http.Request)(int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid actor id")
	}

	return id, nil
}