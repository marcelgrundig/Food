package main

import (
	"github.com/marcelgrundig/Food/handlers"
)

func (app *Application) routes(handler handlers.Handler) {

	apiGroup := app.server.Group("/api/v1")

	apiGroup.GET("/health", handler.HealthCheck)
	apiGroup.HEAD("/health", handler.HealthCheck)
	apiGroup.GET("/status", handler.Status)

	publicAuthRoutes := apiGroup.Group("/auth")
	{
		publicAuthRoutes.POST("/register", handler.HandleRegister)
		publicAuthRoutes.POST("/login", handler.HandleLogin)
		publicAuthRoutes.POST("/forgot/password", handler.HandleForgotPassword)
		publicAuthRoutes.POST("/reset/password", handler.HandleResetPassword)
	}
	privateAuthRoutes := apiGroup.Group("/auth", app.appMiddleware.CookieAuthMiddleware)
	{
		privateAuthRoutes.GET("/authenticated/user", handler.GetAuthenticatedUser)
		privateAuthRoutes.GET("/user/all", handler.GetAllUsers)
		privateAuthRoutes.POST("/logout", handler.HandleLogout)
	}

}
