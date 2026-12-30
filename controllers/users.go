package controllers

import (
	"AuthInGo/dto"
	"AuthInGo/services"
	"AuthInGo/utils"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
	// 1. Get ID from URL
	id := chi.URLParam(r, "id")

	// 2. Convert string to int64
	userID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || userID <= 0 {
		utils.WriteJsonErrorResponse(
			w,
			http.StatusBadRequest,
			"invalid user ID",
			err,
		)
		return
	}

	// 3. Call service
	user, err := uc.UserService.GetUserById(userID)
	if err != nil {
		utils.WriteJsonErrorResponse(
			w,
			http.StatusInternalServerError,
			"failed to fetch user",
			err,
		)
		return
	}

	// 4. Return response
	utils.WriteJsonSuccessResponse(
		w,
		http.StatusOK,
		"User fetched successfully",
		user,
	)
}

func (uc *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	payload := r.Context().Value("payload").(dto.CreateUserRequestDTO)
	fmt.Println("Payload received in CreateUser:", payload)

	err := uc.UserService.CreateUser(&payload)
	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to create user", nil)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusCreated, "User created successfully", nil)
}

func (uc *UserController) LoginUser(w http.ResponseWriter, r *http.Request) {

	payload := r.Context().Value("payload").(dto.LoginUserRequesttDTO)
	// var payload dto.LoginUserRequesttDTO

	fmt.Println("Payload received in LoginUser:", payload)
	jwtToken, err := uc.UserService.LoginUser(&payload)

	// fmt.Println("JWT Token generated in LoginUser:", jwtToken)

	if err != nil {
		utils.WriteJsonErrorResponse(w, http.StatusInternalServerError, "Failed to login user", err)
		return
	}

	utils.WriteJsonSuccessResponse(w, http.StatusOK, "User logged in successfully", jwtToken)
	// fmt.Println("JWT Token generated in LoginUser:", jwtToken)
}
