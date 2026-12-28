package routes

import (
	"net/http"
	"strings"

	"github.com/Ahmednassar26/task-management-api/handlers"
)

func RegisterTaskRoutes() {
	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetTasks(w, r)

		case http.MethodPost:
			handlers.CreateTask(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")

		if id == "" || strings.Contains(id, "/") {
			http.NotFound(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			handlers.GetTaskByID(w, r)

		case http.MethodPut:
			handlers.UpdateTask(w, r)

		case http.MethodDelete:
			handlers.DeleteTask(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
