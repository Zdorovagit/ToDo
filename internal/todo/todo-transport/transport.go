package todotransport

import (
	"database/sql"
	"net/http"
)

type TodoHadler interface {
	HadleGetTaskByName(name string) (string, error)
	HandlePostTask(name string) (sql.Result, error)
	HandleUpdateTask(name, newName string) (sql.Result, error)
	HandleDeleteTask(name string) (sql.Result, error)
	HandleGetHangingTasks() ([]string, error)
	HandleGetCompletedTasks() ([]string, error)
}

func newHandler(http.ServeMux)
