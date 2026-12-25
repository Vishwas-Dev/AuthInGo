package controllers

import (
	"AuthInGo/services"
	"fmt"
	"net/http"
)

type UserController struct {
	UserService services.UserService
}

func NewUserController(_userService services.UserService) *UserController {
	return &UserController{
		UserService: _userService,
	}
}

type User struct {
	Username string `json:"Username"`
}

func (uc *UserController) GetUserById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching user in UserController")
	uc.UserService.GetUserById()
	w.Write([]byte("user details endpoint done"))
}
func (uc *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("createUser called in UserController")
	uc.UserService.CreateUser()
	w.Write([]byte("user creation endpoint done"))
}
func (uc *UserController) LoginUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("LoginUser called in UserController")
	uc.UserService.LoginUser()
	w.Write([]byte("user login endpoint done"))
}
