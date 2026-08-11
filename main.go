package main

import (
	"fmt"
	"log"
	"net/http"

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
	repo := &GenreRepo{DB: db}
	genreHandler := &GenreHandler{gnrRepo: repo}

	actorRepo := &ActorRepo{DB: db}
	actorService := &ActorService{repo: actorRepo}
	actorHandler := &ActorHandler{service: actorService}

	fmt.Println(sqliteVersion)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/genres", genreHandler.GetAll)

	mux.HandleFunc("GET /api/actors", actorHandler.GetAll)

	fmt.Println("Server is running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

}
