package api

import (
	"fmt"
	"net/http"
	"time"
)

func Init() {

	http.Handle("/", http.FileServer(http.Dir("./web")))
	http.Handle("/favicon.ico", http.FileServer(http.Dir("./web")))
	http.Handle("/js/scripts.min.js", http.FileServer(http.Dir("./web")))
	http.Handle("/css/style.css", http.FileServer(http.Dir("./web")))

	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", doneHandler)

}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	var (
		now time.Time
		err error
	)

	// Получаем значения GET-параметров
	nowGet := r.FormValue("now")
	dateGet := r.FormValue("date")
	repeatGet := r.FormValue("repeat")

	if nowGet == "" {
		now = time.Now()
	} else {
		now, err = time.Parse("20060102", nowGet)
		if err != nil {
			http.Error(w, "Ошибка в дате запроса", http.StatusInternalServerError)
			return
		}
	}

	nextDate, err := NextDate(now, dateGet, repeatGet)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if nextDate == "" {
		http.Error(w, "Ошибка при расчёте даты", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "%s", nextDate)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		addTaskHandler(w, r)

	case http.MethodGet:
		requestTaskHandler(w, r)

	case http.MethodPut:
		updateTaskHandler(w, r)

	case http.MethodDelete:
		deleteTaskHandler(w, r)

	default:
		http.Error(w, "Запрос не поддерживается", http.StatusInternalServerError)
	}
}
