package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"main.go/pkg/db"
)

// Проверка даты
func checkDate(task *db.Task) error {

	var (
		next string
	)

	now := time.Now()
	nowZiro := now.Truncate(24 * time.Hour)

	if task.Date == "" {
		task.Date = nowZiro.Format("20060102")
		return nil
	}

	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		return fmt.Errorf("Неверный формат поля date %s", err)
	}

	if t.Equal(nowZiro) {
		return nil
	}

	if afterNow(nowZiro, t) {

		if task.Repeat == "" {
			task.Date = nowZiro.Format("20060102")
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
		writeJsonId(w, 0, err)
		return
	}

	if task.Title == "" {
		writeJsonId(w, 0, errors.New("Поле title пустое"))
		return
	}

	err = checkDate(&task)

	if err != nil {
		writeJsonId(w, 0, err)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJsonId(w, 0, err)
		return
	}

	writeJsonId(w, id, nil)

}
