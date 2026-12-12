package routes

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

// feedAnswer is a feed in an answer to GET /api/feeds, and the answer to POST /api/feeds.
type feedAnswer struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	UnreadCount int    `json:"unread_count"`
}

// fail answers status with the API's one error shape: a code for the web app to act on and a message it can show.
func fail(c fiber.Ctx, status int, code, message string) error {
	if err := c.Status(status).JSON(fiber.Map{"error": fiber.Map{"code": code, "message": message}}); err != nil {
		return fmt.Errorf("answer %s: %w", code, err)
	}
	return nil
}
