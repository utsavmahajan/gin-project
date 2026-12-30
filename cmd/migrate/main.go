package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please Provide a Migration direction: 'up' or 'down'")
	}
	direction := os.Args[1]

	db, err := sql.Open("sqlite", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatal(err)
	}

	const dir = "cmd/migrate/migrations"
	switch direction {
	case "up":
		if err := goose.Up(db, dir); err != nil {
			log.Fatal(err)
		}
	case "down":
		if err := goose.Down(db, dir); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal("Invalid direction. Use 'up' or 'down'")
	}
}