package db

import (
	"database/sql"
	"fmt"
	"log"

	// Importing the SQLC-generated package.
	// This contains all the strongly-typed query methods (CreateCoach, CreateClient, etc.)
	sqlc "github.com/BryanntttG/coach-app-api/internal/db/sqlc"

	// pgx PostgreSQL driver (stdlib-compatible)
	// `_` means it’s imported only for side-effects: registering the driver.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// ConnectDB opens a connection to PostgreSQL using the provided DB credentials.
// It returns a *sql.DB which represents a live connection pool.
// This DB object is used later by SQLC to execute queries.
func ConnectDB(host, port, user, password, name string) *sql.DB {

	// Build the PostgreSQL connection string (DSN)
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		user, password, host, port, name,
	)

	// Open a connection using the pgx driver
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		// Fatal logs the message and stops the program immediately
		log.Fatalf("Cannot open DB: %v", err)
	}

	// Ping verifies that the database is reachable
	if err := db.Ping(); err != nil {
		log.Fatalf("Cannot connect to DB: %v", err)
	}

	log.Println("Connected to Postgres!")
	return db
}

// NewStore creates and returns a SQLC "Queries" object.
// This object contains all auto-generated DB methods (CreateCoach, GetCoachByID, etc.)
// It acts as your "database store" layer.
func NewStore(db *sql.DB) *sqlc.Queries {
	return sqlc.New(db)
}
