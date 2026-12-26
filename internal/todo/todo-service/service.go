package todo

import (
	"database/sql"
	"errors"
	"log"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type store interface {
	GetAllTasks(name string) ([]models.Task, error)
	CreateTask(id int, user_name, name string) (sql.Result, error)
	UpdateTask(id int, newName string) (sql.Result, error)
	DeleteTask(name string) (sql.Result, error)
	TasksToComplete() (*sql.Rows, error)
	CompletedTasks() (*sql.Rows, error)
}

type TodoService struct {
	Repo store
}

// Takes all retrieved tasks from db and formats it into a slice of tasks.
// Catches and throws err into the transport layer to display it.
func (t *TodoService) HadleGetAllTasks(name string) ([]models.Task, error) {
	tasks, err := t.Repo.GetAllTasks(name)
	log.Println(tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (t *TodoService) HandlePostTask(id int, user_name, name string) (sql.Result, error) {
	if len(name) < 1 {
		return nil, errors.New("task without name")
	}
	res, err := t.Repo.CreateTask(id, user_name, name)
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
