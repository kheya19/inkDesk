package routes

import (
	"inkDesk/handlers"

	"github.com/gofiber/fiber/v2"
)

func EventRoutes(router fiber.Router) {

	router.Post("/", handlers.CreateEvent)
	router.Get("/:userID", handlers.ListEvents)
	router.Delete("/:id", handlers.DeleteEvent)
}
