package http

import (
	"ecommerce-app/controllers"
	"github.com/gofiber/fiber/v2"
)

func GetOrderItems(c *fiber.Ctx) error {
	status, result := controllers.GetOrderItemsController(c)
	return c.Status(status).JSON(result)
}
