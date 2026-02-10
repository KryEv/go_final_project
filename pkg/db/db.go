package db

import (
	"database/sql"
	"log"
	"os"

	"github.com/fatih/color"
	_ "modernc.org/sqlite"
)

const (
	creatTable = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR(128) NOT NULL DEFAULT ''
);
`
	creatIndexDate = "CREATE INDEX indexDate ON scheduler (date);"
)

var DB *sql.DB // БД

var TODO_DBFILE = os.Getenv("TODO_DBFILE")

// Проверка на наличие БД. Создание БД. Подключениек к БД.
func Init() error {

	var install bool

	// Проверка на наличие БД
	_, err := os.Stat(TODO_DBFILE)

	if err != nil {
		install = true
	}

	DB, err = sql.Open("sqlite", TODO_DBFILE)

	if err != nil {
		return err
	}

	// Тест подключения к БД
	err = DB.Ping()
	if err != nil {
		log.Fatal("DB not open") ////////////////////////////////////////////////
		return err
	}

	if install == true {

		_, err := DB.Exec(creatTable)

		if err != nil {
			return err
		}

		_, err = DB.Exec(creatIndexDate)

		if err != nil {
			return err
		}

	}

	color.Blue("\nБД готова к работе\n\n")

	return nil

}

// Закрытие БД
func Close() {

	err := DB.Close()

	if err != nil {
		log.Printf("Ошибка при закрытии БД: %v", err)
	}
}
