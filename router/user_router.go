package router

import (
	"AuthInGo/controllers"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type UserController struct {
	userController *controllers.UserController
}

func NewUserController(uc *controllers.UserController) Router {
	return &UserController{
		userController: uc,
	}
}

func (ur *UserController) Register(r chi.Router) {
	r.With(middlewares.JWTAuthMiddleware).Get("/user/{id}", ur.userController.GetUserById)
	r.With(middlewares.UserCreateRequestValidator).Post("/singup", ur.userController.CreateUser)
	r.With(middlewares.UserLoginRequestValidator).Post("/login", ur.userController.LoginUser)
}
