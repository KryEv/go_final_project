package db

import (
	"database/sql"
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

var TODO_DBFILE = os.Getenv("TODO_DBFILE")

func Init() error {

	// Проверка на наличие БД
	_, err := os.Stat(TODO_DBFILE)

	var install bool

	if err != nil {
		install = true
	}

	db, err := sql.Open("sqlite", TODO_DBFILE)

	if err != nil {
		return err
	}

	defer db.Close()

	if install == true {

		_, err := db.Exec(creatTable)

		if err != nil {
			return err
		}

		_, err = db.Exec(creatIndexDate)

		if err != nil {
			return err
		}

	}

	color.Blue("\nБД готова к работе\n\n")

	return nil

}
