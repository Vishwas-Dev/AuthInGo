package services

import (
	db "AuthInGo/db/repositories"
	"AuthInGo/utils"
	"fmt"
)

type UserService interface {
	GetUserById() error
	CreateUser() error
	LoginUser() error
}

type UserServiceImpl struct {
	userRepository db.UserRepository
}

func NewUserService(_userRepository db.UserRepository) UserService {
	return &UserServiceImpl{
		userRepository: _userRepository,
	}
}

func (u *UserServiceImpl) GetUserById() error {
	fmt.Println("Fetching user in UserService")
	u.userRepository.GetByID()
	return nil
}
func (u *UserServiceImpl) CreateUser() error {
	fmt.Println("Creating user in UserService")
	password := "password_example"
	hashedPassword, err := utils.HashPassword(password)

	if err != nil {
		return nil
	}
	u.userRepository.Create("username1.example", "user1@example.com", hashedPassword)
	return nil
}

func (u *UserServiceImpl) LoginUser() error {
	// response := utils.CheckPasswordHash("password_example", "$2a$10$jQmUaSExSz.up3yj7MQ.AeGJtjOKJCTG2C31AunfHKd1OCRYeizrG")
	// fmt.Println("Loging response", response)
	// userEmail := "user1@example.com"
	// userPassword := "password_example"

	return nil

}
