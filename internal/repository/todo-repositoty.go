package repository

import (
	"database/sql"

	"github.com/Zdorovagit/ToDo/internal/models"
)

// Retrievs all tasks that user has.
//
// Takes a username as a parameter from JWT token to pass it to the subquery that takes id of user
// by comparing given and stored name
func (r *Repo) GetAllTasks(name string) ([]models.Task, error) {
	tasks, err := r.db.Query(`
	SELECT t.id, t.name, t.isdone
	FROM tasks t
	JOIN users u ON t.user_id = u.id
	WHERE u.name = $1`, name)
	if err != nil {
		return nil, err
	}
	if tasks.Err() != nil {
		return nil, err
	}
	defer tasks.Close()

	var taskList = make([]models.Task, 0, 2)
	for tasks.Next() {
		var task models.Task
		if err := tasks.Scan(&task.Id, &task.Name, &task.Done); err != nil {
			return nil, err
		}
		taskList = append(taskList, task)
	}

	return taskList, nil
}

func (r *Repo) CreateTask(id int, user_name, name string) (sql.Result, error) {
	res, err := r.db.Exec(`
	WITH id_of_user AS (
	SELECT id
	FROM users
	WHERE name = $1)
	INSERT INTO tasks (id, name, user_id) 
	SELECT $2, $3, id
	FROM id_of_user`, user_name, id, name)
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
