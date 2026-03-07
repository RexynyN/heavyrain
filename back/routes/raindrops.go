package routes

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

func startTorrent(ctx fiber.Ctx) error {
	return fmt.Errorf("Nope")
}

func pauseTorrent(ctx fiber.Ctx) error {
	return fmt.Errorf("!")
}

func deleteTorrent(ctx fiber.Ctx) error {
	return fmt.Errorf("Nope")
}

func RainDropsRouter(router fiber.Router) {
	router.Post("/start?", startTorrent)
	router.Get("/pause", pauseTorrent)
	router.Get("/pause")

}
