package api

import (
	"errors"
	"net/http"

	"main.go/pkg/db"
)

// Ответ на запрос данных из БД по id
func requestTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		writeJsonId(w, 0, errors.New("Поле ID пустое"))
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		writeJsonId(w, 0, err)
		return
	}

	writeJson(w, &task)

}
