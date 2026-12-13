package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func initDB(connString string) *pgxpool.Pool {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, connString)

	if err != nil {
		log.Fatalf("Unable to connect to the database: %v\n", err)
	}

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS students (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		course VARCHAR(100),
		year INT	
	);
	`
	if _, err := pool.Exec(ctx, createTableQuery); err != nil {
		log.Fatalf("Failed to create: %v\n", err)
	}

	return pool
}