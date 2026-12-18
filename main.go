package main

import (
	"AuthInGo/app"
	"AuthInGo/config"
	"AuthInGo/config/db"

	// "AuthInGo/config/db"
	"log"
)

func main() {
	// Load environment variables
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	// 1. Create MySQL connection
	database, err := db.SetupDB()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	// 2. Create application configuration
	appConfig := app.NewConfig(":" + cfg.Port)

	// 3. Inject database into Application
	application := app.NewApplication(appConfig, database)

	// 4. Start application
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
