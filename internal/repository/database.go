package repository

import (
	"database/sql"
)

// Unificated struct to be passed to work with Database clearer.
type Repo struct {
	db *sql.DB
}

// DB generator.
func NewRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

// A function that provides connection to a database.
//
// Returns a connection to a db if successful.
//
// Otherwise returns an error.
func Connect() (*sql.DB, error) {
	db, err := sql.Open("pgx", "postgres://postgres:KakashkaAdmina228@localhost:6767/todo")
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
