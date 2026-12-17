package configs

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func InitDB() *sql.DB {

	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("PG_USERNAME"),
		os.Getenv("PG_PASSWORD"),
		os.Getenv("PG_HOST"),
		os.Getenv("PG_PORT"),
		os.Getenv("PG_DEFAULT_DATABASE"),
		os.Getenv("PG_SSLMODE"),
	)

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
