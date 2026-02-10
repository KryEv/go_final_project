package server

import (
	"context"
	"net/http"
	"os"

	"github.com/KryEv/go_final_project/pkg/api"
	"github.com/KryEv/go_final_project/pkg/system"
	"github.com/fatih/color"
)

var (
	TODO_PORT = os.Getenv("TODO_PORT")
)

// Запуск сервера
func Run() {

	api.Init()

	color.Green("#############################")
	color.HiGreen("	Запускаем сервер")
	color.Green("#############################")

	color.HiBlue("\nАдрес сервера: http://localhost:%s\n\n", TODO_PORT)

	server := &http.Server{Addr: ":" + TODO_PORT}

	done := make(chan bool)

	// Запуск сервера
	go func() {

		err := server.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			panic(err)
		}

		done <- true
	}()

	// Ждём сигнала завершения
	<-system.Quit

	err := server.Shutdown(context.Background())
	if err != nil {
		color.Red("Ошибка при завершении сервера: %v", err)
	}

	<-done // Ждём завершения ListenAndServe

	color.Red("#############################")
	color.HiRed("Завершаем работу сервера")
	color.Red("#############################")
}
