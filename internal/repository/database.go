package repository

import (
	"database/sql"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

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

func (r *Repo) UpdateTask(id int, newName string) (sql.Result, error) {
	res, err := r.db.Exec("UPDATE tasks SET name = $1 WHERE id = $2", newName, id)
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
