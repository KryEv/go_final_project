package main

import (
	"log"

	"main.go/pkg/db"
	"main.go/pkg/server"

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

	// Запуск сервера
	server.Run()

}
