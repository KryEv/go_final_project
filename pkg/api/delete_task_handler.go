package api

import (
	"errors"
	"net/http"

	"github.com/KryEv/go_final_project/pkg/db"
)

// Удаление задачи
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		writeJsonId(w, 0, 400, errors.New("Поле ID пустое"))
		return
	}

	err := db.DeleteTask(id)

	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte("{}"))
}
