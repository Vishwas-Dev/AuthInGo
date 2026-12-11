package main

import (
	"AuthInGo/app"
	"AuthInGo/config"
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

	application.Run()
}
