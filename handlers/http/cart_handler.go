package http

import (
	"ecommerce-app/controllers"
	"ecommerce-app/middleware"
	"ecommerce-app/models"
	"github.com/gofiber/fiber/v2"
)

// GetCart godoc
// @Summary Get user's cart
// @Description Retrieve items in the user's cart
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /cart [get]
func GetCart(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)
	cart, err := controllers.GetCartController(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch cart"})
	}
	return c.JSON(cart)
}

// AddToCart godoc
// @Summary Add item to cart
// @Description Add a product to the user's cart
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param cart body models.Cart true "Cart item"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /cart [post]
func AddToCart(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)

	var cart models.Cart
	if err := c.BodyParser(&cart); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	cart.UserID = userID
	if err := controllers.AddToCartController(cart); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not add to cart"})
	}

	return c.JSON(fiber.Map{"message": "Added to cart"})
}
