package db

import "fmt"

type Task struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat,omitempty"`
}

// AddTask для добавления задачи в базу данных
func AddTask(task *Task) (int64, error) {
	var id int64
	// Определите запрос для вставки данных в таблицу scheduler
	query := "INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)"

	// Выполнение запроса с передачей параметров из структуры Task
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	// Получение идентификатора последней вставленной записи
	id, err = res.LastInsertId()
	if err != nil {
		return 0, err // Возвращаем 0 и ошибку, если не удалось получить идентификатор
	}

	return id, nil
}

// Tasks для извлечения списка задач из базы данных
func Tasks(limit int) ([]*Task, error) {
	rows, err := db.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task

	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	// Возвращаем пустой слайс, если задач нет
	if len(tasks) == 0 {
		return []*Task{}, nil
	}

	return tasks, nil
}

// GetTask предназначена для извлечения одной задачи из базы данных по её id
func GetTask(id string) (*Task, error) {
	row := db.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id=?", id)
	var t Task
	if err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateTask предназначена для обновления существующей задачи в базе данных
func UpdateTask(task *Task) error {
	// Обновляем все основные поля задачи
	query := "UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?"

	// Выполняем запрос к базе данных
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	// Метод RowsAffected() возвращает количество записей, к которым
	// была применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("incorrect id for updating task: %d", task.ID)
	}

	return nil
}

// DeleteTask для удаления задачи
func DeleteTask(id string) error {
	// Подготовка SQL-запроса для удаления задачи
	query := "DELETE FROM scheduler WHERE id = ?"

	// Выполнение запроса
	result, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("could not delete task: %v", err)
	}

	// Проверка, была ли удалена хотя бы одна запись
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("could not get rows affected: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no task found with id: %s", id)
	}

	return nil
}
