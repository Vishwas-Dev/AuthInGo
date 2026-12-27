package controllers

import (
	"AuthInGo/dto"
	"AuthInGo/services"
	"AuthInGo/utils"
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

func (uc *UserController) GetUserById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching user in UserController")
	uc.UserService.GetUserById(int64(1))
	w.Write([]byte("user details endpoint done"))
}

func (uc *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("createUser called in UserController")
	uc.UserService.CreateUser()
	w.Write([]byte("user creation endpoint done"))
}

func (uc *UserController) LoginUser(w http.ResponseWriter, r *http.Request) {

	var payload dto.LoginUserReqeustDTO

	if jsonErr := utils.ReadJsonResponse(r, &payload); jsonErr != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "something went wrong while loggin in ", jsonErr)
		return
	}

	fmt.Println("Payload received in LoginUser:", payload)
	if validatorErr := utils.Validate.Struct(payload); validatorErr != nil {
		utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "invalid input data", validatorErr)
		return
	}

	jwtToken, err := uc.UserService.LoginUser(&payload)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to login user", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User logged in successfully", jwtToken)
}
