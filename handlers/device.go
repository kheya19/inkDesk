package handlers

import (
	"inkDesk/config"
	"inkDesk/models"

	"github.com/gofiber/fiber/v2"
)

type CreateDeviceInput struct {
	Name string `json:"name"`
}

func CreateDevice(c *fiber.Ctx) error {
	var input CreateDeviceInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if input.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "name is required"})
	}

	device := models.Device{
		Name: input.Name,
	}

	if err := config.DB.Create(&device).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create device"})
	}

	return c.Status(201).JSON(device)
}
