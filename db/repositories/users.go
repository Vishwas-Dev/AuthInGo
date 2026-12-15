package db

import (
	"fmt"
)

type UserRepository interface {
	Create() error
}

type UserRepositoryImpl struct {
	// db *sql.DB
}

func NewUSerRepository() UserRepository {
	return &UserRepositoryImpl{
		// db: db,
	}
}

func (u *UserRepositoryImpl) Create() error {
	fmt.Println("User is being Created...")
	return nil
}
