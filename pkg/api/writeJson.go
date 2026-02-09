package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func writeJson(w http.ResponseWriter, data any) {

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка отправки ответа: %v", err)
	}

}

type Response struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

func writeJsonId(w http.ResponseWriter, id int64, err error) {

	var response Response

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		response = Response{Error: err.Error()}
	} else {
		w.WriteHeader(http.StatusOK)
		idResp := strconv.Itoa(int(id))
		response = Response{ID: idResp}
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Ошибка отправки ответа: %v", err)
	}
}
