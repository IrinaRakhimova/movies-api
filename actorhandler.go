package main

import (
	"encoding/json"
	"net/http"
)

type ActorHandler struct {
	service *ActorService
}

func (h *ActorHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	actors, err := h.service.GetAll()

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