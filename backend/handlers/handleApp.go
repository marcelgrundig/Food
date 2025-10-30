package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type healthCheck struct {
	Health bool `json:"health"`
}

func (h *Handler) HealthCheck(c echo.Context) error {
	data := healthCheck{
		Health: true,
	}
	return c.JSON(http.StatusOK, data)
}

type status struct {
	Version int `json:"version"`
}

func (h *Handler) Status(c echo.Context) error {
	data := status{
		Version: 1,
	}
	return c.JSON(http.StatusOK, data)
}
