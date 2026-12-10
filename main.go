package main

import (
	"AuthInGo/app"
)

func main() {
	cfg := app.NewConfig(":8080") // set the server to listen
	app := app.NewApplication(cfg)

	app.Run()
}
