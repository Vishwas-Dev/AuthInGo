package router

import (
	"AuthInGo/controllers"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type Router interface {
	Register(r chi.Router)
}

func SetupRouter(UserRouter Router) *chi.Mux {
	chiRouter := chi.NewRouter()
	// middleware for validating requests
	chiRouter.Use(middlewares.RequestValidator)
	chiRouter.Get("/ping", controllers.PingHandler)
	UserRouter.Register(chiRouter)

	return chiRouter
}
