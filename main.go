package main

import (
	"fmt"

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

	fmt.Println(sqliteVersion)

	// genre := Genre{

	// 	Name: "Rom-com",
	// }

	//fmt.Println(CreateGenres(db, genre))

    // fmt.Println(DeleateGenres(db, 200))
}
