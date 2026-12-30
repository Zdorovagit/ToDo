package todo

import (
	"errors"
	"log"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type store interface {
	TakeTask(name string) ([]models.Task, error)
	NewTask(id int, user_name, name string) (string, error)
	RemoveTask(name, userName string) (string, error)
	UpdateTask(name, newName, userName string) (string, error)
	SetTaskDone(name, userName string, isdone bool) (string, error)
	TakeUndoneTasks(userName string) ([]models.Task, error)
	TakeDoneTasks(userName string) ([]models.Task, error)
}

type TodoService struct {
	Repo store
}

// Takes all retrieved tasks from db and formats it into a slice of tasks.
// Catches and throws err into the transport layer to display it.
func (t *TodoService) GetAllTasks(name string) ([]models.Task, error) {
	if len(name) < 1 {
		return nil, errors.New("Task without name")
	}
	tasks, err := t.Repo.TakeTask(name)
	log.Println(tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// Creates new task, taking its name from request and username from parsed token
func (t *TodoService) PostTask(id int, user_name, name string) (string, error) {
	if len(name) < 1 {
		return "", errors.New("Task without name")
	}
	res, err := t.Repo.NewTask(id, user_name, name)
	if err != nil {
		return "", err
	}
	return res, nil
}

func (t *TodoService) DeleteTask(name, userName string) (string, error) {
	if len(name) < 1 {
		return "", errors.New("Task without name")
	}
	res, err := t.Repo.RemoveTask(name, userName)
	if err != nil {
		return "", err
	}
	return res, nil
}

func (t *TodoService) UpdateTaskName(name, newName, userName string) (string, error) {
	switch {
	case len(name) < 1:
		return "", errors.New("Task without name")
	case len(newName) < 1:
		return "", errors.New("Cannot change name to none")
	}
	res, err := t.Repo.UpdateTask(name, newName, userName)
	if err != nil {
		return "", err
	}
	return res, nil
}

func (t *TodoService) UpdateTaskDone(name, userName string, isdone bool) (string, error) {
	if len(name) < 1 {
		return "", errors.New("Task without name")
	}

	res, err := t.Repo.SetTaskDone(name, userName, isdone)
	if err != nil {
		return "", err
	}

	return res, nil
}

func (t *TodoService) GetUndoneTasks(userName string) ([]models.Task, error) {

	undoneTasks, err := t.Repo.TakeUndoneTasks(userName)
	if err != nil {
		return nil, err
	}

	return undoneTasks, nil
}

func (t *TodoService) GetDoneTasks(userName string) ([]models.Task, error) {
	doneTasks, err := t.Repo.TakeDoneTasks(userName)
	if err != nil {
		return nil, err
	}

	return doneTasks, nil
}
