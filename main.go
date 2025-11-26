package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go_gorm/config"
	"go_gorm/controller"
	"log"
	"net/http"
)

func main() {
	config.ConnectDatabase()
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	userController := controller.NewUserController()
	router.Post("/create", userController.CreateUser)
	router.Put("/update", userController.UpdateUser)
	router.Delete("/{id}", userController.DeleteUser)

	err := http.ListenAndServe(":3030", router)
	if err != nil {
		log.Fatal("err listenAndServe: ", err)
		return
	}

	return
}
