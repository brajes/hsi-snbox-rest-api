package handler

import "github.com/labstack/echo/v4"

func RegisterPath(e *echo.Group) {
	e.GET("/ping", healthCheck)
}

func healthCheck(c echo.Context) error {
	var response struct {
		Message string `json:"message"`
	}

	response.Message = "pong"

	return c.JSON(200, response)
}
