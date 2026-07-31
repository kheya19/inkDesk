package routes

import (
	"inkDesk/handlers"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(router fiber.Router) {
	router.Post("/request-otp", handlers.RequestOTP)
	router.Post("/verify-login", handlers.VerifyLogin)

}
