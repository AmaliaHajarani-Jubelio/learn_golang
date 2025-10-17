package main

import (
	"fmt"

	"github.com/AmaliaHajarani-Jubelio/learn-golang/pkg/logger"
	"github.com/gofiber/fiber/v3"
)

var Log *logger.StandardLogger

const (
	PORT = 3001
)

func init() {
	Log = logger.NewStandardLogger("simple-api")
}

func main() {
	app := fiber.New()

	Log.Infof("Starting server on port %d", PORT)

	app.Get("/health", func(c fiber.Ctx) error {
		Log.Info("Received health check request")
		return c.SendString("Healthy")
	})

	Log.Fatal(app.Listen(fmt.Sprintf(":%d", PORT)))
}
