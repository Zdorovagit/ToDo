package todo

import (
	"database/sql"
)

type store interface {
	GetTaskByName(name string) *sql.Row
	CreateTask(name string) (sql.Result, error)
	UpdateTask(name, newName string) (sql.Result, error)
	DeleteTask(name string) (sql.Result, error)
	TasksToComplete() (*sql.Rows, error)
	CompletedTasks() (*sql.Rows, error)
}

type TodoService struct {
	repo store
}

func (t TodoService) HadleGetTaskByName(name string) (string, error) {
	task := t.repo.GetTaskByName(name)
	var result string

	err := task.Scan(&result)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (t TodoService) HandlePostTask(name string) (sql.Result, error) {
	res, err := t.repo.CreateTask(name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t TodoService) HandleUpdateTask(name, newName string) (sql.Result, error) {
	res, err := t.repo.UpdateTask(name, newName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t TodoService) HandleDeleteTask(name string) (sql.Result, error) {
	res, err := t.repo.DeleteTask(name)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t TodoService) HandleGetHangingTasks() ([]string, error) {
	result := make([]string, 50)

	rows, err := t.repo.TasksToComplete()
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

func (t TodoService) HandleGetCompletedTasks() ([]string, error) {
	result := make([]string, 50)

	rows, err := t.repo.CompletedTasks()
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
