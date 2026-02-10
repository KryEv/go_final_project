package api

import (
	"net/http"

	"github.com/KryEv/go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

var limit = 30 // Ограничение на колличество возвращаемых задач при запросе клиента

// Чтение всех задач из БД
func tasksHandler(w http.ResponseWriter, r *http.Request) {

	tasks, err := db.Tasks(limit)

	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
