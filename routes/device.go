package routes

import (
	"inkDesk/handlers"

	"github.com/gofiber/fiber/v2"
)

func DeviceRoutes(router fiber.Router) {
	router.Post("/create-device", handlers.CreateDevice)
	router.Patch("/update-device/:id", handlers.UpdateDevice)
	router.Get("/frame/:id", handlers.GetFrameData)
}
