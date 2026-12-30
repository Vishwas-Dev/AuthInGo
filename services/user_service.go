package services

import (
	env "AuthInGo/config"
	db "AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/models"
	"AuthInGo/utils"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type UserService interface {
	GetUserById(id int64) (*models.User, error)
	CreateUser(payload *dto.CreateUserRequestDTO) error
	LoginUser(payload *dto.LoginUserRequesttDTO) (string, error)
}

type UserServiceImpl struct {
	userRepository db.UserRepository
}

func NewUserService(_userRepository db.UserRepository) UserService {
	return &UserServiceImpl{
		userRepository: _userRepository,
	}
}

func (u *UserServiceImpl) GetUserById(id int64) (*models.User, error) {
	fmt.Println("Fetching user in UserService")
	user, err := u.userRepository.GetByID(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (u *UserServiceImpl) CreateUser(payload *dto.CreateUserRequestDTO) error {
	fmt.Println("Creating user in UserService")
	// password := "password_example"

	hashedPassword, err := utils.HashPassword(payload.Password)

	if err != nil {
		return err
	}
	err = u.userRepository.Create(payload.UserName, payload.Email, hashedPassword)
	if err != nil {
		return err
	}

	return nil
}

func (u *UserServiceImpl) LoginUser(payload *dto.LoginUserRequesttDTO) (string, error) {
	// pre
	userEmail := payload.Email
	userPassword := payload.Password

	// step 1
	user, err := u.userRepository.GetByEmail(userEmail)
	if err != nil {
		fmt.Println("User not found", err)
		return "", err // 1. Stop execution here so `result.Email` doesn't crash
	}

	// step 2
	if user == nil {
		fmt.Println("No user found with this given email", userEmail)
		return "", fmt.Errorf("No user found with email: %s", userEmail)
	}

	// step 3
	isPasswordValid := utils.CheckPasswordHash(userPassword, user.Password)

	if !isPasswordValid {
		fmt.Println("Password does not match")
		return "", nil
	}

	// step 4
	jwtPayload := jwt.MapClaims{
		"email": user.Email,
		"id":    user.ID,
	}

	jwtSecret := env.GetEnv("JWT_SECRET", "TOKEN")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtPayload)
	// fmt.Println("JWT Token generated in UserService:", token)

	tokenString, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		fmt.Println("Error signing token", err)
		return "", err
	}

	fmt.Println("JWT Token:", tokenString)
	fmt.Println("User Login in Successfully")

	return tokenString, nil

}
