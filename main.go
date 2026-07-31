package main

import (
	"log"

	"inkDesk/config"
	"inkDesk/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	app := fiber.New()

	api := app.Group("/api")
	auth := api.Group("/auth")
	device := api.Group("/device")
	event := api.Group("/events")

	routes.AuthRoutes(auth)
	routes.DeviceRoutes(device)
	routes.EventRoutes(event)

	err := app.Listen(":3000")
	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("Server is running on port 3000")
	}

}
