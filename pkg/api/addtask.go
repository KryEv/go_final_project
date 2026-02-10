package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/KryEv/go_final_project/pkg/db"
)

// Формат даты
const formatDate = "20060102"

// Проверка даты
func checkDate(task *db.Task) error {

	var (
		next string
	)

	now := time.Now()
	nowZiro := now.Truncate(24 * time.Hour)

	if task.Date == "" {
		task.Date = nowZiro.Format(formatDate)
		return nil
	}

	t, err := time.Parse(formatDate, task.Date)
	if err != nil {
		return fmt.Errorf("Неверный формат поля date %s", err)
	}

	if t.Equal(nowZiro) {
		return nil
	}

	if afterNow(nowZiro, t) {

		if task.Repeat == "" {
			task.Date = nowZiro.Format(formatDate)
			return nil
		}

		next, err = NextDate(nowZiro, task.Date, task.Repeat)
		if err != nil {
			return err
		}

		task.Date = next

	}

	return nil
}

// Добавление задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {

	var (
		task db.Task
	)

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJsonId(w, 0, 400, err)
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

	id, err := db.AddTask(&task)
	if err != nil {
		writeJsonId(w, 0, 500, err)
		return
	}

	writeJsonId(w, id, 200, nil)

}
