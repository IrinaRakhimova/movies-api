package main 


import (
    "errors"
    "net/http"
)

func handleError(w http.ResponseWriter, err error){
	if errors.Is(err, ErrNotFound){
	 http.Error(w, err.Error(), http.StatusNotFound)
	 return 
	}
	if errors.As(err, &HasAssociatedMoviesError{}){
		http.Error(w, err.Error(), http.StatusBadRequest)
		return 
	}
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}