package services

import (
	env "AuthInGo/config"
	db "AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/utils"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type UserService interface {
	GetUserById(id int64) error
	CreateUser() error
	LoginUser(payload *dto.LoginUserReqeustDTO) (string, error)
}

type UserServiceImpl struct {
	userRepository db.UserRepository
}

func NewUserService(_userRepository db.UserRepository) UserService {
	return &UserServiceImpl{
		userRepository: _userRepository,
	}
}

func (u *UserServiceImpl) GetUserById(id int64) error {
	fmt.Println("Fetching user in UserService")
	u.userRepository.GetByID(id)
	return nil
}

func (u *UserServiceImpl) CreateUser() error {
	fmt.Println("Creating user in UserService")
	password := "password_example"
	hashedPassword, err := utils.HashPassword(password)

	if err != nil {
		return nil
	}
	u.userRepository.Create("username14.example", "user14@example.com", hashedPassword)
	return nil
}

func (u *UserServiceImpl) LoginUser(payload *dto.LoginUserReqeustDTO) (string, error) {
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

	tokenString, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		fmt.Println("Error signing token", err)
		return "", err
	}

	fmt.Println("JWT Token:", tokenString)
	fmt.Println("User Login in Successfully")

	return tokenString, nil

}
