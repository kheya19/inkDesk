package main

import (
	"log"

	"inkDesk/config"
	"inkDesk/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	app := fiber.New()

	app.Post("/request-otp", handlers.RequestOTP)
	app.Post("/verify-login", handlers.VerifyLogin)

	log.Println("Server is running on port 3000")

	err := app.Listen(":3000")
	if err != nil {
		log.Fatal(err)
	}
}
