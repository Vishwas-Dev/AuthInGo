package main

import (
	"AuthInGo/app"
	"AuthInGo/config"
	"AuthInGo/config/db"
	"log"
)

func main() {
	// Load environment variables
	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal(err)
	}
	// Create server configuration
	appConfig := app.NewConfig(":" + cfg.Port)
	// Create application
	application := app.NewApplication(appConfig)

	// 2. Connect to MySQL
	database := db.SetupDB()
	defer database.Close()

	application.Run()
}
