package main

import (
	"AuthInGo/app"
	"AuthInGo/config"
)

func main() {
	// Load environment variables
	cfg := config.LoadConfig()

	// Create server configuration
	appConfig := app.NewConfig(":" + cfg.Port)

	// Create application
	application := app.NewApplication(appConfig)

	application.Run()
}
