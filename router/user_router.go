package router

import (
	"AuthInGo/controllers"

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
	r.Post("/singup", ur.userController.RegisterUser)
}
