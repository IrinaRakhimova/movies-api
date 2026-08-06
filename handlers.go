package main 


import (
    "errors"
    "net/http"
)

func handleError(w http.ResponseWriter, err error){
	if errors.Is(err, ErrNotFound){
		http.Error(w, err.Error(), http.StatusNotFound)
	}
}