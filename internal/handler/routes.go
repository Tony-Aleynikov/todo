package handler

import "net/http"

func RegisterRoutes(srv *http.ServeMux, taskHandler *TaskHandler) {
	srv.HandleFunc("POST /tasks", taskHandler.Create)
	srv.HandleFunc("GET /tasks", taskHandler.GetTasks)
}
