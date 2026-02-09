package api

import (
	"net/http"

	"main.go/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// Чтение всех задач из БД
func tasksHandler(w http.ResponseWriter, r *http.Request) {

	tasks, err := db.Tasks(30)

	if err != nil {
		writeJsonId(w, 0, err)
		return
	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
