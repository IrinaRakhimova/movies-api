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
	actors, err := h.service.GetAllActorsService()

	if err != nil {
		http.Error(w, "Failed to retrieve actors: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(actors); err != nil {
		http.Error(w, "Failed to retrieve actors: "+err.Error(), http.StatusInternalServerError)
		return
	}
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