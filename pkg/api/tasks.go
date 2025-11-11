package api

import (
	"final/pkg/db"
	"net/http"
	"strconv"
)

// обработчик пути /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	limit := 100
	items, err := db.Tasks(limit)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	out := make([]map[string]string, 0, len(items))
	for _, t := range items {
		out = append(out, map[string]string{
			"id":      strconv.FormatInt(t.ID, 10),
			"date":    t.Date,
			"title":   t.Title,
			"comment": t.Comment,
			"repeat":  t.Repeat,
		})
	}
	writeJSON(w, map[string]any{"tasks": out}, http.StatusOK)
}
