package db

import (
	"AuthInGo/models"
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

	// step: 1: Prepare the SQL statement
	query := "SELECT id, username, email, password, created_at, updated_at FROM users WHERE id =?"

	// Step: 2: Execute the query
	row := u.db.QueryRow(query, 1) // Assuming you want to fetch user with ID 1

	// step: 3 Process the result
	user := &models.User{}

	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with the given ID")
			return nil
		} else {
			fmt.Println("Error scanning user:", err)
			return nil
		}
	}

	// Step 4: Print the user details
	fmt.Println("User fetched successfully:", user)

	return nil
}
