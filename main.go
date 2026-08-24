package main

import (
	"fmt"
	"log"
	"net/http"

	"movies/handler"
	"movies/repository"
	"movies/service"

	_ "github.com/glebarez/go-sqlite"
)

func main() {
	// Connect to the SQLite database
	db, err := InitDB("./my.db")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()
	fmt.Println("Connected to the SQLite database successfully.")

	// Get the version of SQLite
	var sqliteVersion string
	err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
	if err != nil {
		fmt.Println(err)
		return
	}
	repo := &repository.GenreRepo{DB: db}
	genreHandler := &handler.GenreHandler{GnrRepo: repo}

	actorRepo := &repository.ActorRepo{DB: db}
	actorService := &service.ActorService{Repo: actorRepo}
	actorHandler := &handler.ActorHandler{Service: actorService}

	fmt.Println(sqliteVersion)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/genres", genreHandler.GetAll)
	mux.HandleFunc("POST /api/genres", genreHandler.Create)
	mux.HandleFunc("GET /api/genres/{id}", genreHandler.GetByID)
	mux.HandleFunc("PATCH /api/genres/{id}", genreHandler.Update)
	mux.HandleFunc("DELETE /api/genres/{id}", genreHandler.Delete)

	mux.HandleFunc("GET /api/actors", actorHandler.GetAllActorsHandler)
	mux.HandleFunc("POST /api/actors", actorHandler.CreateActorHandler)
	mux.HandleFunc("GET /api/actors/{id}", actorHandler.GetActorByIdHandler)
	mux.HandleFunc("PATCH /api/actors/{id}", actorHandler.UpdateActorHandler)
	mux.HandleFunc("DELETE /api/actors/{id}", actorHandler.DeleteActorHandler)

	fmt.Println("Server is running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

}
