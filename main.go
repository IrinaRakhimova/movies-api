package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"movies/handler"
	"movies/repository"
	"movies/service"

	_ "github.com/mattn/go-sqlite3"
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

	if len(os.Args) > 1 && os.Args[1] == "--seed" {
		if err := SeedDB(db); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Sample data added successfully.")
		return
	}

	// Get the version of SQLite
	var sqliteVersion string
	err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
	if err != nil {
		fmt.Println(err)
		return
	}
	repo := &repository.GenreRepo{DB: db}
	genreService := &service.GenreService{Repo: repo}
	genreHandler := &handler.GenreHandler{GnrRepo: genreService}

	actorRepo := &repository.ActorRepo{DB: db}
	actorService := &service.ActorService{Repo: actorRepo}
	actorHandler := &handler.ActorHandler{Service: actorService}

	movieRepo := &repository.MovieRepo{DB: db}
	movieService := &service.MovieService{Repo: movieRepo}
	movieHandler := &handler.MovieHandler{Service: movieService}
	genreService.MovieService = movieService
	actorService.MovieService = movieService

	fmt.Println(sqliteVersion)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/genres", genreHandler.GetAll)
	mux.HandleFunc("POST /api/genres", genreHandler.Create)
	mux.HandleFunc("GET /api/genres/{id}", genreHandler.GetByID)
	mux.HandleFunc("PATCH /api/genres/{id}", genreHandler.Update)
	mux.HandleFunc("DELETE /api/genres/{id}", genreHandler.Delete)

	mux.HandleFunc("GET /api/actors", actorHandler.GetActorsHandler)
	mux.HandleFunc("POST /api/actors", actorHandler.CreateActorHandler)
	mux.HandleFunc("GET /api/actors/{id}", actorHandler.GetActorByIDHandler)
	mux.HandleFunc("PATCH /api/actors/{id}", actorHandler.UpdateActorHandler)
	mux.HandleFunc("DELETE /api/actors/{id}", actorHandler.DeleteActorHandler)

	mux.HandleFunc("GET /api/movies", movieHandler.ListMoviesHandler)
	mux.HandleFunc("POST /api/movies", movieHandler.CreateMovieHandler)
	mux.HandleFunc("GET /api/movies/search", movieHandler.SearchMoviesHandler)
	mux.HandleFunc("GET /api/movies/{id}", movieHandler.GetMovieByIdHandler)
	mux.HandleFunc("PATCH /api/movies/{id}", movieHandler.UpdateMovieHandler)
	mux.HandleFunc("DELETE /api/movies/{id}", movieHandler.DeleteMovieHandler)
	mux.HandleFunc("GET /api/movies/{id}/actors", movieHandler.GetMovieActorsHandler)

	fmt.Println("Server is running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

}
