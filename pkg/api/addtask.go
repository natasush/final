package api

import (
	"encoding/json"
	"final/pkg/db"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// обработчик для /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, map[string]any{"error": "id is required"}, http.StatusBadRequest)
			return
		}
		t, err := db.GetTask(id)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()}, http.StatusNotFound)
			return
		}
		m := map[string]string{
			"id":      strconv.FormatInt(t.ID, 10),
			"date":    t.Date,
			"title":   t.Title,
			"comment": t.Comment,
			"repeat":  t.Repeat,
		}
		writeJSON(w, m, http.StatusOK)
	}
}

// case http.MethodPost в func taskHandler
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var task Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]any{"error": "bad request"}, http.StatusBadRequest)
		return
	}

	// Проверка наличия обязательного поля 'title'
	if task.Title == "" {
		writeJSON(w, map[string]any{"error": "field 'title' is required"}, http.StatusBadRequest)
		return
	}

	// Проверка формата даты
	if len(task.Date) > 0 {
		if _, err := time.Parse("20060102", task.Date); err != nil {
			writeJSON(w, map[string]any{"error": "invalid date format"}, http.StatusBadRequest)
			return
		}
	}

	// Проверка и корректировка даты (включая repeat)
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// Добавление задачи в базу данных (таблица scheduler)
	res, err := db.Exec("INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)",
		task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]any{"error": "internal"}, http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, map[string]any{"id": id}, http.StatusCreated)
}

// проверка даты
func checkDate(task *Task) error {
	now := time.Now()
	today := now.Format("20060102")

	// Пустая дата -> сегодня
	if task.Date == "" {
		task.Date = today
	}

	// Валидация формата
	if _, err := time.Parse("20060102", task.Date); err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	// Если есть правило повторения — продвигаем только если дата в прошлом,
	// иначе оставляем указанную дату (например, когда указано "today").
	if len(strings.TrimSpace(task.Repeat)) > 0 {
		if task.Date < today {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("invalid repeat rule: %w", err)
			}
			task.Date = next
		}
		return nil
	}

	// Без правила повторения — дата не должна быть в прошлом
	if task.Date < today {
		task.Date = today
	}
	return nil
}

// writeJSON используется для формирования и отправки JSON-ответов клиенту
func writeJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// case http.MethodPut в func taskHandler
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим JSON из тела запроса
	var taskData map[string]any
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		writeJSON(w, map[string]any{"error": "bad request"}, http.StatusBadRequest)
		return
	}

	var task Task

	// Обрабатываем ID - может быть строкой или числом
	if idVal, ok := taskData["id"]; ok {
		switch v := idVal.(type) {
		case string:
			if v != "" {
				taskID, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					writeJSON(w, map[string]any{"error": "invalid id format"}, http.StatusBadRequest)
					return
				}
				task.ID = taskID
			}
		case float64:
			task.ID = int64(v)
		case int64:
			task.ID = v
		case int:
			task.ID = int64(v)
		}
	}

	// Если ID не найден в теле, пробуем получить из URL
	if task.ID == 0 {
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, map[string]any{"error": "id is required"}, http.StatusBadRequest)
			return
		}
		taskID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			writeJSON(w, map[string]any{"error": "invalid id format"}, http.StatusBadRequest)
			return
		}
		task.ID = taskID
	}

	// Обрабатываем остальные поля
	if title, ok := taskData["title"].(string); ok {
		task.Title = title
	}
	if date, ok := taskData["date"].(string); ok {
		task.Date = date
	}
	if comment, ok := taskData["comment"].(string); ok {
		task.Comment = comment
	}
	if repeat, ok := taskData["repeat"].(string); ok {
		task.Repeat = repeat
	}

	// Проверка наличия обязательного поля 'title'
	if task.Title == "" {
		writeJSON(w, map[string]any{"error": "field 'title' is required"}, http.StatusBadRequest)
		return
	}

	// Проверка формата даты
	if len(task.Date) > 0 {
		if _, err := time.Parse("20060102", task.Date); err != nil {
			writeJSON(w, map[string]any{"error": "invalid date format"}, http.StatusBadRequest)
			return
		}
	}

	// Проверка и корректировка даты (включая repeat)
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// Преобразуем api.Task в db.Task
	dbTask := &db.Task{
		ID:      task.ID,
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}

	// Обновление задачи в базе данных
	if err := db.UpdateTask(dbTask); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{"id": task.ID}, http.StatusOK)
}
