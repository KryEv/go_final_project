package api

import (
	"errors"
	"net/http"

	"github.com/KryEv/go_final_project/pkg/db"
)

// Ответ на запрос данных из БД по id
func requestTaskHandler(w http.ResponseWriter, r *http.Request) {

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

	writeJson(w, &task)

}
