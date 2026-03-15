package response

import "github.com/gofiber/fiber/v2"

// JSON sends a standardized JSON response
func JSON(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(fiber.Map{
		"status":  status,
		"success": status >= 200 && status < 300,
		"data":    data,
	})
}

// Success sends a 200 OK response
func Success(c *fiber.Ctx, data any) error {
	return JSON(c, fiber.StatusOK, data)
}

func OK(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func Created(c *fiber.Ctx, data interface{}, message string) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": func() string {
			if message == "" {
				return "Created Successfully"
			} else {
				return message
			}
		}(),
		"data": data,
	})
}
