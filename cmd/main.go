package main

import (
	"fmt"
	"net/http"
	"todo/internal/handler"
	"todo/internal/repository"
	"todo/internal/service"
)

func main() {
	repo := repository.NewTaskRepositoryMemory()
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, h)

	fmt.Println("Server started on port 8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}
}
