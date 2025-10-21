package router

import (
	"database/sql"
	"myAppTask/src/handlers"
	"myAppTask/src/repository"
	"myAppTask/src/services"

	"github.com/gorilla/mux"
)

func SetupRouter(db *sql.DB) *mux.Router {
	repo := repository.NewRepository(db)
	service := services.NewService(repo)
	handler := handlers.NewHandler(service)

	r := mux.NewRouter()
	r.HandleFunc("/tasks", handler.CreateTask).Methods("POST")
	r.HandleFunc("/tasks", handler.ListTasks).Methods("GET")
	r.HandleFunc("/tasks/{id}/complete", handler.UpdateTask).Methods("PUT")
	r.HandleFunc("/tasks/{id}", handler.DeleteTask).Methods("DELETE")
	return r
}
