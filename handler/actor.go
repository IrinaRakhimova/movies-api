package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"movies/repository"
	"movies/service"
)

type ActorHandler struct {
	Service *service.ActorService
}

func (h *ActorHandler) GetAllActorsHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var actors []repository.Actor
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

func (h *ActorHandler) GetActorByIdHandler (w http.ResponseWriter, r *http.Request){
	id, err := parseActorId(r)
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

func (h *ActorHandler) GetActorsByNameHandler (w http.ResponseWriter, r *http.Request) {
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
	var input repository.CreateActorRequest

	if err := decodeJSON(r, &input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.CreateActorService(input)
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

	var input repository.UpdateActorRequest

	if err := decodeJSON(r, &input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	actor, err := h.Service.UpdateActorService(id, input)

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