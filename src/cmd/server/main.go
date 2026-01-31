package main

import (
	"dummyjson/src/internal/adaptors/persistance"
	"dummyjson/src/internal/config"
	userhandler "dummyjson/src/internal/interfaces/input/api/rest/handler"
	"dummyjson/src/internal/interfaces/input/api/rest/routes"
	"dummyjson/src/internal/usecase"
	"log"
	"net/http"
)

func main() {

	config, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	database, err := persistance.ConnectToDatabase(config)
	if err != nil {
		log.Fatalf("Failed to connect to database : %v", err)
	}

	UserRepo := persistance.NewUserRepo(database)
	UserService := usecase.NewUserService(UserRepo)
	userHandler := userhandler.NewUserHandler(UserService)

	router := routes.InitRoutes(&userHandler)

	err = http.ListenAndServe(":8080", router)

	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

}
