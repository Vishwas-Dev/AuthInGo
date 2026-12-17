package db

import (
	"AuthInGo/config/helper"
	"database/sql"
	"fmt"
	"log"

	"github.com/go-sql-driver/mysql"
)

// SetupDB initializes the MySQL connection.
func SetupDB() (*sql.DB, error) {
	cfg := mysql.NewConfig()

	// Read MySQL credentials and configuration.
	username, err := helper.MustGetEnv("db_username")
	if err != nil {
		return nil, err
	}
	cfg.User = username

	password, err := helper.MustGetEnv("db_password")
	if err != nil {
		return nil, err
	}
	cfg.Passwd = password

	net, err := helper.MustGetEnv("DB_net")
	if err != nil {
		return nil, err
	}
	cfg.Net = net

	addr, err := helper.MustGetEnv("DB_Addr")
	if err != nil {
		return nil, err
	}
	cfg.Addr = addr

	dbName, err := helper.MustGetEnv("db_name")
	if err != nil {
		return nil, err
	}
	cfg.DBName = dbName

	// Open database connection pool.
	database, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("opening MySQL connection: %w", err)
	}

	// Verify database connectivity.
	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("connecting to MySQL: %w", err)
	}

	log.Println("✅ Successfully connected to MySQL!")

	return database, nil
}
