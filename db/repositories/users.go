package db

import (
	"database/sql"
	"fmt"
)

type UserRepository interface {
	GetByID() error
}

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

func (u *UserRepositoryImpl) GetByID() error {
	fmt.Println("User is being retrieved...")
	return nil
}
