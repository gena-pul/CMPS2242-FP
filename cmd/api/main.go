package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

// application struct shared across all handlers
type application struct {
	db *sql.DB
}

// entry point
func main() {
	dsn := "postgres://holidays:holidays@localhost:5432/holidays?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := app.routes()

	// Logging routes for clarity
	log.Println("Starting server on :4000")
	log.Println()
	log.Println("  GET /api/holidays/current-month")
	log.Println("  GET /api/holidays/occasions")
	log.Println("  GET /api/holidays/dates")
	log.Println("  GET /api/holidays/days")
	log.Println("  GET /api/holidays/today")
	log.Println("  GET /api/holidays/next")
	log.Println("  GET /api/holidays/this-month")
	log.Println("  GET /api/holidays/next-month")
	log.Println("  GET /api/holidays/year")
	log.Println("  GET /api/health")

	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
