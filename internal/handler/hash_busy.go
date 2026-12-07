package handler

import (
	"github.com/gofiber/fiber/v2"
)

// hashingBusy answers a request that could not get a password-hashing slot in time.
//
// It is a 503 and not a 401. The password was never checked, so to call it wrong would lock out
// a user who typed it correctly, for exactly as long as the server is busy. Retry-After tells a
// client that the answer is about the server and is temporary.
func hashingBusy(c *fiber.Ctx) error {
	c.Set(fiber.HeaderRetryAfter, "1")
	return c.Status(fiber.StatusServiceUnavailable).
		JSON(fiber.Map{"error": "server busy — try again shortly"})
}
