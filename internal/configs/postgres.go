package configs

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func InitDB(connStr string) *sql.DB {

	db, err := sql.Open("postgres", connStr)

	// Checks for driver configs (doesn't reach out over the network)
	if err != nil {
		log.Fatalf("Invalid DB driver config: %v", err)
	}

	// Verify live network connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Could not connect to PostgreSQL: %v", err)
	}

	log.Println("Successfully connected to PostgreSQL")
	return db
}
