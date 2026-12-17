package db

import (
	"AuthInGo/config/helper"
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

// ConnectDB initializes the MySQL connection
func SetupDB() *sql.DB {
	cfg := mysql.NewConfig()

	cfg.User = helper.MustGetEnv("db_username")   // Fails if missing OR empty ("")
	cfg.Passwd = helper.MustGetEnv("db_password") // Fails ONLY if missing (allows "")
	cfg.Net = helper.MustGetEnv("DB_net")
	cfg.Addr = helper.MustGetEnv("DB_Addr")
	cfg.DBName = helper.MustGetEnv("db_name")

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
