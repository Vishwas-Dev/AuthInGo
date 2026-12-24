package db

import (
	"AuthInGo/models"
	"database/sql"
	"errors"
	"fmt"
)

type UserRepository interface {
	GetByID(id int64) (*models.User, error)
	Create(username string, email string, hashedPassword string) error
	GetAllUsers() ([]*models.User, error)
	DeleteByID(id int64) error
	GetByEmail(email string) (*models.User, error)
}

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

// ==================================================
// GET ALL USERS API
// ==================================================

func (u *UserRepositoryImpl) GetAllUsers() ([]*models.User, error) {
	query := "SELECT id, username, email, password, created_at, updated_at FROM users"

	rows, err := u.db.Query(query)
	if err != nil {
		fmt.Println("Error while executing query:", err)
		return nil, err
	}
	defer rows.Close() // 1. Sets the reminder to close when GetAllUsers() ends

	// Process the result
	users := []*models.User{} // 2. Creating slice (array) to store the data

	for rows.Next() {
		user := &models.User{} // 3. Create a new User struct pointer for each row
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.Password,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			fmt.Println("Error while scanning rows:", err)
			return nil, err
		}

		users = append(users, user) // 4. Add each user pointer to the slice
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Error during rows iteration:", err)
		return nil, err
	}

	return users, nil
}

// ==================================================
// DELETE USER BY ID API
// ==================================================

func (u *UserRepositoryImpl) DeleteByID(id int64) error {
	query := "DELETE FROM users WHERE id = ?"

	result, err := u.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)

	}
	if rowsAffected == 0 {
		return fmt.Errorf("no user found with id %d", id)
	}

	fmt.Println("User deleted successfully, rows affected:", rowsAffected)

	return nil
}

// ==================================================
// GET USER BY EMAIL API
// ==================================================

func (u *UserRepositoryImpl) GetByEmail(email string) (*models.User, error) {
	// step: 1: Prepare the SQL statement
	query := "SELECT id,  email, password FROM users WHERE email =?"

	// Step: 2: Execute the query
	row := u.db.QueryRow(query, email)

	// step: 3 Process the result
	user := &models.User{}

	err := row.Scan(&user.ID, &user.Email, &user.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	// Step 4: Print the user details
	fmt.Println("User fetched successfully:")
	return user, nil
}

// ==================================================
// CREATE USER API
// ==================================================

func (u *UserRepositoryImpl) Create(username string, email string, hashedPassword string) error {
	query := "INSERT INTO users (username, email, password) VALUES (?,?,?)"

	result, err := u.db.Exec(query, username, email, hashedPassword)

	if err != nil {
		fmt.Println("Error inserting user:", err)
		return err
	}

	rowsAffected, rowErr := result.RowsAffected()

	if rowErr != nil {
		fmt.Println("Error getting rows affected", rowErr)
		return rowErr
	}

	if rowsAffected == 0 {
		fmt.Println("No rows were affected, user not created")
		return nil
	}

	fmt.Println("User created successfully, rows affected:", rowsAffected)

	return nil
}

// ==================================================
// GET USER BY ID API
// ==================================================

func (u *UserRepositoryImpl) GetByID(id int64) (*models.User, error) {
	fmt.Println("User is being retrieved...")

	// step: 1: Prepare the SQL statement
	query := "SELECT id, username, email, password, created_at, updated_at FROM users WHERE id =?"

	// Step: 2: Execute the query
	row := u.db.QueryRow(query, id)

	// step: 3 Process the result
	user := &models.User{}

	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with the given ID")
			return nil, err
		} else {
			fmt.Println("Error scanning user:", err)
			return nil, err
		}
	}

	// Step 4: Print the user details
	fmt.Println("User fetched successfully:", user)

	return user, nil
}
