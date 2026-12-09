package todo

import (
	"database/sql"
)

type store interface {
	GetTaskByName(name string) *sql.Row
	CreateTask(name string) (sql.Result, error)
	UpdateTask(id int, newName string) (sql.Result, error)
	DeleteTask(name string) (sql.Result, error)
	TasksToComplete() (*sql.Rows, error)
	CompletedTasks() (*sql.Rows, error)
}

type TodoService struct {
	Repo store
}

func (t *TodoService) HadleGetTaskByName(name string) (string, error) {
	task := t.Repo.GetTaskByName(name)
	var result string

	err := task.Scan(&result)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (t *TodoService) HandlePostTask(name string) (sql.Result, error) {
	res, err := t.Repo.CreateTask(name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TodoService) HandleUpdateTask(id int, newName string) (sql.Result, error) {
	res, err := t.Repo.UpdateTask(id, newName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TodoService) HandleDeleteTask(name string) (sql.Result, error) {
	res, err := t.Repo.DeleteTask(name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TodoService) HandleGetHangingTasks() ([]string, error) {
	result := make([]string, 50)

	rows, err := t.Repo.TasksToComplete()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		if err = rows.Scan(result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (t *TodoService) HandleGetCompletedTasks() ([]string, error) {
	result := make([]string, 50)

	rows, err := t.Repo.CompletedTasks()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		if err = rows.Scan(result); err != nil {
			return nil, err
		}
	}
	return result, nil
}
