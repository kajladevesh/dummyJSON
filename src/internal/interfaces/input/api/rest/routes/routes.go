package routes

import (
	userhandler "dummyjson/src/internal/interfaces/input/api/rest/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func InitRoutes(userHandler *userhandler.UserHandler) http.Handler {
	r := chi.NewRouter()

	r.Post("/login", userHandler.HandleLogin)
	r.Get("/auth/me", userHandler.HandleAuthentication)

	return r
}
