package server

import (
	"net/http"
	"os"

	"github.com/fatih/color"
	"main.go/pkg/api"
)

var TODO_PORT = os.Getenv("TODO_PORT")

// Запуск сервера
func Run() {

	api.Init()

	color.Green("#############################")
	color.HiGreen("	Запускаем сервер")
	color.Green("#############################")

	color.HiBlue("\nАдрес сервера: http://localhost:%s\n", TODO_PORT)

	err := http.ListenAndServe(":"+TODO_PORT, nil)
	if err != nil {
		panic(err)
	}

	color.Red("#############################")
	color.HiRed("	Завершаем работу сервера")
	color.Red("#############################")

}
