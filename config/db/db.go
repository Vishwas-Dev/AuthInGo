package db

import (
	"AuthInGo/config/helper"
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
)

// ConnectDB initializes the MySQL connection
func SetupDB() (*sql.DB, error) {
	cfg := mysql.NewConfig()

	cfg.User, err = helper.MustGetEnv("db_username") // Fails if missing OR empty ("")

	cfg.Passwd, err = helper.MustGetEnv("db_password") // Fails if missing or empty
	cfg.Net, err = helper.MustGetEnv("DB_net")
	cfg.Addr, err = helper.MustGetEnv("DB_Addr")
	cfg.DBName, err = helper.MustGetEnv("db_name")

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}

	log.Println("✅ Successfully connected to MySQL!")

	return db
}
