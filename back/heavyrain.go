package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rexynyn/heavyrain/routes"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	rainDropsRouter := app.Group("/raindrops")

	rainDropsRouter.Route("/", routes.RainDropsRouter)

	app.Listen("0.0.0.0:2415")
}
