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

func (r *Repo) GetTaskByName(name string) *sql.Row {
	return r.db.QueryRow("SELECT name, completed FROM tasks WHERE name = $1", name)
}

func (r *Repo) CreateTask(name string) (sql.Result, error) {
	res, err := r.db.Exec("INSERT INTO tasks (name) VALUES ($1)", name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Repo) UpdateTask(name, newName string) (sql.Result, error) {
	res, err := r.db.Exec("UPDATE tasks SET name = $1 WHERE name = $2", newName, name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Repo) DeleteTask(name string) (sql.Result, error) {
	res, err := r.db.Exec("DELETE FROM tasks WHERE name = $1", name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Repo) TasksToComplete() (*sql.Rows, error) {
	rows, err := r.db.Query("Select * FROM tasks WHERE completed = false")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return rows, nil
}

func (r *Repo) CompletedTasks() (*sql.Rows, error) {
	rows, err := r.db.Query("Select * FROM tasks WHERE completed = true")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return rows, nil
}
