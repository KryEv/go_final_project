package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/KryEv/go_final_project/pkg/db"
)

// Отметка о выполнение задачи
func doneHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		writeJsonId(w, 0, 400, errors.New("Поле ID пустое"))
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeJsonId(w, 0, 500, err)
		}

		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusOK)

		w.Write([]byte("{}"))

		return
	}

	now := time.Now()

	date, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	err = db.UpdateDate(date, id)
	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte("{}"))

}
