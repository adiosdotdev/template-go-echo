package main

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	app := echo.New()
	app.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello from Adios Echo")
	})
	app.GET("/healthz", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	})

	if err := app.Start(":" + port); err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}
