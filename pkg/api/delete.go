package api

import (
	"final/pkg/db"
	"net/http"
	"time"
)

// обработчик для /api/task/done
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]any{"error": "id is required"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]any{"error": "task not found"}, http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		// Если задача одноразовая, удаляем её
		err := db.DeleteTask(id)
		if err != nil {
			writeJSON(w, map[string]any{"error": "could not delete task"}, http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{}, http.StatusOK)
		return
	}

	// Если задача периодическая, обновляем дату следующего выполнения
	now := time.Now()
	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]any{"error": "could not calculate next date"}, http.StatusInternalServerError)
		return
	}

	// Обновляем задачу с новой датой
	dbTask := &db.Task{
		ID:      task.ID,
		Date:    nextDate,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}

	err = db.UpdateTask(dbTask)
	if err != nil {
		writeJSON(w, map[string]any{"error": "could not update task date"}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}

// case http.MethodDelete в func taskHandler
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем ID задачи из URL
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]any{"error": "id is required"}, http.StatusBadRequest)
		return
	}

	// Удаляем задачу из базы данных
	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}
