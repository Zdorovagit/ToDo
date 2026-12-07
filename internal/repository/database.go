package repository

import (
	"database/sql"
	"os"
)

type Repo struct {
	db *sql.DB
}

func newRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func Connect() (*sql.DB, error) {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func (r *Repo) GetByName(name string) error {
	row := r.db.QueryRow("SELECT name, completed FROM tasks WHERE name = $1", name)

}

func (r *Repo) CreateTask(name string) error {
	_, err := r.db.Exec("INSERT INTO tasks (name) VALUES ($1)", name)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repo) DeleteTask(name string) error {
	_, err := r.db.Exec("DELETE FROM tasks WHERE name = $1", name)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repo) UpdateTask(name string) error {
	_, err := r.db.Exec("UPDATE ")
}
