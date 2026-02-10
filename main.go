package main

import (
	"log"

	"github.com/KryEv/go_final_project/pkg/db"
	"github.com/KryEv/go_final_project/pkg/server"

	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv/autoload"
)

func main() {

	// Переменные окружения
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Работа с БД
	err = db.Init()
	if err != nil {
		panic(err)
	}

	// Отложенное закрытие БД
	defer db.Close()

	// Запуск сервера
	server.Run()

}
