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
	UpdateTask(name, newName, userName string) (sql.Result, error)
	DeleteTask(name, userName string) (sql.Result, error)
	TasksToComplete(userName string) ([]models.Task, error)
	CompletedTasks(userName string) ([]models.Task, error)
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

// Creates new task, taking its name from request and username from parsed token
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

func (t *TodoService) HandleUpdateTask(name, newName, userName string) (sql.Result, error) {
	res, err := t.Repo.UpdateTask(name, newName, userName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TodoService) HandleDeleteTask(name, userName string) (sql.Result, error) {
	res, err := t.Repo.DeleteTask(name, userName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TodoService) HandleGetHangingTasks(userName string) ([]models.Task, error) {

	undoneTasks, err := t.Repo.TasksToComplete(userName)
	if err != nil {
		return nil, err
	}

	return undoneTasks, nil
}

func (t *TodoService) HandleGetCompletedTasks(userName string) ([]models.Task, error) {
	doneTasks, err := t.Repo.TasksToComplete(userName)
	if err != nil {
		return nil, err
	}

	return doneTasks, nil
}
