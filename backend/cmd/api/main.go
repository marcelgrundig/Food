package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/marcelgrundig/Food/handlers"
	"github.com/marcelgrundig/Food/mailer"
	"github.com/marcelgrundig/Food/middlewares"
	"github.com/marcelgrundig/Food/shared"
)

type Application struct {
	logger        echo.Logger
	server        *echo.Echo
	handler       handlers.Handler
	appMiddleware middlewares.AppMiddleware
}

func main() {
	var socket string

	if os.Getenv("APP_MODE") == "PROD" {
		port := os.Getenv("APP_PORT")
		socket = ":" + port
	} else {
		err := godotenv.Load()
		if err != nil {
			log.Fatal("Error loading .env file")
		}
	}

	appMode := os.Getenv("APP_MODE")
	port := os.Getenv("APP_PORT")

	if appMode == "DEV" {
		socket = "127.0.0.1:" + port
	} else if appMode == "PROD" {
		socket = ":" + port
	}

	e := echo.New()

	db, err := shared.NewPostgres()
	if err != nil {
		e.Logger.Fatal(err.Error())
	}

	appMailer := mailer.NewMailer(e.Logger)

	h := handlers.Handler{
		DB:     db,
		Logger: e.Logger,
		Mailer: appMailer,
	}
	appMiddleware := middlewares.AppMiddleware{
		DB:     db,
		Logger: e.Logger,
	}
	app := Application{
		logger:        e.Logger,
		server:        e,
		handler:       h,
		appMiddleware: appMiddleware,
	}
	e.Use(middleware.Logger())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://127.0.0.1:5174", "http://localhost:5174", "http://127.0.0.1:5173", "http://localhost:5173", "http://192.168.2.106:5173"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.DELETE},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))
	app.routes(h)
	fmt.Println(app)
	e.Logger.Fatal(e.Start(socket))
}
