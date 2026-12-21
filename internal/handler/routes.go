package handler

import "net/http"

func RegisterRoutes(srv *http.ServeMux, taskHandler *TaskHandler) {
	srv.HandleFunc("POST /tasks", taskHandler.Create)
	srv.HandleFunc("GET /tasks", taskHandler.GetTasks)
	srv.HandleFunc("GET /tasks/{id}", taskHandler.GetTask)
	srv.HandleFunc("DELETE /tasks/{id}", taskHandler.Delete)
	srv.HandleFunc("PATCH /tasks/{id}", taskHandler.Patch)
}
