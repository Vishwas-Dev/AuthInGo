package app

import (
	"fmt"
	"net/http"
	"time"
)

// Config holds the configuration for the server.
type Config struct {
	Addr string //PORT
}

type Application struct {
	Config Config
}

// constructor for Config
func NewConfig(addr string) Config {
	return Config{
		Addr: addr,
	}
}

// constructor for Application
func NewApplication(cfg Config) *Application {
	return &Application{
		Config: cfg,
	}
}

func (app *Application) Run() error {

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      nil,              // TODO: setup a chi router and put it here
		ReadTimeout:  10 * time.Second, // set read timeout to 10sec
		WriteTimeout: 10 * time.Second, // set write timeout to 10sec
	}
	fmt.Println("Starting server on", app.Config.Addr)

	return server.ListenAndServe()
}
