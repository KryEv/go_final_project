package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Функция которая будет добавлять задачу в таблицу scheduler и возвращает идентификатор добавленной записи
func AddTask(task *Task) (int64, error) {

	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)`
	res, err := DB.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))

	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

// Чтение списка задач из БД
func Tasks(limit int) ([]*Task, error) {

	var tasks []*Task

	rows, err := DB.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date DESC LIMIT ?;", limit)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(tasks) == 0 {
		tasks = []*Task{}
	}

	return tasks, nil
}

// Чтение задачи из БД по id
func GetTask(id string) (*Task, error) {

	task := Task{}

	row := DB.QueryRow("SELECT * FROM scheduler WHERE ID = :id", sql.Named("id", id))
	err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err != nil {
		return nil, err
	}

	return &task, nil

}

// Обновление параметров задачи в БД
func UpdateTask(task *Task) error {

	query := `UPDATE scheduler SET Date = :date, Title = :title, Comment = :comment, Repeat = :repeat WHERE ID = :id`
	res, err := DB.Exec(query, sql.Named("id", &task.ID),
		sql.Named("date", &task.Date), sql.Named("title", &task.Title),
		sql.Named("comment", &task.Comment), sql.Named("repeat", &task.Repeat))

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}

	return nil

}

// Удаление задачи из БД
func DeleteTask(id string) error {

	res, err := DB.Exec("DELETE FROM scheduler WHERE id = :id", sql.Named("id", id))

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for DeleteTask`)
	}

	return nil
}

// Обновление даты задачи после отметки о выполнении
func UpdateDate(next string, id string) error {

	query := `UPDATE scheduler SET Date = :date WHERE ID = :id`
	res, err := DB.Exec(query, sql.Named("id", id), sql.Named("date", next))

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for UpdateDate`)
	}

	return nil

}
