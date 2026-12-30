package repository

import (
	"database/sql"
	"errors"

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

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.New("user with this email already exists")
	}
	return res, nil
}

func (r *Repo) UpdateTask(name, newName, userName string) (sql.Result, error) {
	res, err := r.db.Exec(`
	WITH user_id AS (
	SELECT id
	FROM users u
	WHERE u.name = $3
	)
	UPDATE tasks t SET name = $1 
	FROM user_id
	WHERE t.user_id = user_id.id AND t.name = $2`, newName, name, userName)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.New("user with this email already exists")
	}
	return res, nil
}

func (r *Repo) DeleteTask(name, userName string) (sql.Result, error) {
	res, err := r.db.Exec(`
	DELETE FROM tasks t 
	USING users u
	WHERE t.name = $1 AND u.name = $2 AND t.user_id = u.id`, name, userName)

	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.New("user with this email already exists")
	}

	return res, nil
}

func (r *Repo) TasksToComplete(userName string) ([]models.Task, error) {
	undoneTasks, err := r.db.Query(`
	Select t.id, t.name, t.isdone 
	FROM tasks t
	JOIN users u ON t.user_id = u.id
	WHERE t.isdone = false AND u.name = $1`, userName)
	if err != nil {
		return nil, err
	}
	if undoneTasks.Err() != nil {
		return nil, err
	}
	defer undoneTasks.Close()

	var undoneTasksList = make([]models.Task, 0, 2)
	for undoneTasks.Next() {
		var task models.Task
		if err := undoneTasks.Scan(&task.Id, &task.Name, &task.Done); err != nil {
			return nil, err
		}
		undoneTasksList = append(undoneTasksList, task)
	}

	return undoneTasksList, nil
}

func (r *Repo) CompletedTasks(userName string) ([]models.Task, error) {
	doneTasks, err := r.db.Query(`
	Select t.id, t.name, t.isdone  
	FROM tasks t
	JOIN users u ON t.user_id = u.id
	WHERE isdone = true AND u.name = $1`, userName)
	if err != nil {
		return nil, err
	}
	if doneTasks.Err() != nil {
		return nil, err
	}
	defer doneTasks.Close()

	var doneTasksList = make([]models.Task, 0, 2)
	for doneTasks.Next() {
		var task models.Task
		if err := doneTasks.Scan(&task.Id, &task.Name, &task.Done); err != nil {
			return nil, err
		}
		doneTasksList = append(doneTasksList, task)
	}

	return doneTasksList, nil
}
