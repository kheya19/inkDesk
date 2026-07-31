package handlers

import (
	"time"

	"inkDesk/config"
	"inkDesk/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CreateEventRequest struct {
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	EventDate string `json:"event_date"` // RFC3339 format
	Icon      string `json:"icon"`
}

// CreateEvent creates a new manual event
func CreateEvent(c *fiber.Ctx) error {

	var req CreateEventRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.UserID == "" || req.Title == "" || req.EventDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "user_id, title and event_date are required",
		})
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	var user models.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	eventDate, err := time.Parse(time.RFC3339, req.EventDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid event_date. Use RFC3339 format",
		})
	}

	event := models.FrameEvent{
		UserID:    userID,
		Title:     req.Title,
		EventDate: eventDate,
		Icon:      req.Icon,
	}

	if err := config.DB.Create(&event).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create event",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Event created successfully",
		"event":   event,
	})
}

// ListEvents returns all events for a user
func ListEvents(c *fiber.Ctx) error {

	userID := c.Params("userID")

	id, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user id",
		})
	}

	var events []models.FrameEvent

	if err := config.DB.
		Where("user_id = ?", id).
		Order("event_date ASC").
		Find(&events).Error; err != nil {

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch events",
		})
	}

	return c.JSON(fiber.Map{
		"count":  len(events),
		"events": events,
	})
}

// DeleteEvent deletes an event by ID
func DeleteEvent(c *fiber.Ctx) error {

	eventID := c.Params("id")

	id, err := uuid.Parse(eventID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid event id",
		})
	}

	var event models.FrameEvent

	if err := config.DB.First(&event, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Event not found",
		})
	}

	if err := config.DB.Delete(&event).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete event",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Event deleted successfully",
	})
}
