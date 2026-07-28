package routes

import (
	"inkDesk/handlers"

	"github.com/gofiber/fiber/v2"
)

func DeviceRoutes(router fiber.Router) {
	router.Post("/create-device", handlers.CreateDevice)
}
