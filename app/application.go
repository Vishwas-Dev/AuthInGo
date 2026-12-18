package app

import (
	"AuthInGo/config/db"
	"AuthInGo/controllers"
	storage "AuthInGo/db/repositories"
	"AuthInGo/router"
	"AuthInGo/services"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Config holds the configuration for the server.
type Config struct {
	Addr string //PORT
}

type Application struct {
	Config Config
	Store  storage.Storage
}

// constructor for Config
func NewConfig(addr string) Config {
	return Config{
		Addr: addr,
	}
}

// constructor for Application
func NewApplication(cfg Config, database *sql.DB) *Application {
	return &Application{
		Config: cfg,
		Store:  *storage.NewStorage(database),
	}
}

func (app *Application) Run() error {

	database, err := db.SetupDB()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	ur := storage.NewUserRepository(database)
	us := services.NewUserService(ur)
	uc := controllers.NewUserController(us)
	uRouter := router.NewUserController(uc)

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      router.SetupRouter(uRouter),
		ReadTimeout:  10 * time.Second, // set read timeout to 10sec
		WriteTimeout: 10 * time.Second, // set write timeout to 10sec
	}
	fmt.Println("Starting server on", app.Config.Addr)

	return server.ListenAndServe()
}
