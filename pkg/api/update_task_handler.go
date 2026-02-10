package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/KryEv/go_final_project/pkg/db"
)

// Обновление параметров задачи в БД
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {

	var (
		task db.Task
	)

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	if task.ID == "" {
		writeJsonId(w, 0, 400, errors.New("Поле ID пустое"))
		return
	}

	if task.Title == "" {
		writeJsonId(w, 0, 400, errors.New("Поле title пустое"))
		return
	}

	err = checkDate(&task)

	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	err = db.UpdateTask(&task)

	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte("{}"))
}
