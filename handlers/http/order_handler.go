package http

import (
	"ecommerce-app/controllers"
	"github.com/gofiber/fiber/v2"
)

// GetOrders godoc
// @Summary Get orders
// @Description Retrieve user's orders or seller's orders
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Order
// @Failure 500 {object} map[string]string
// @Router /orders [get]
func GetOrders(c *fiber.Ctx) error {
	return controllers.GetOrdersController(c)
}

// Checkout godoc
// @Summary Checkout cart
// @Description Create separate orders per seller
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /orders/checkout [post]
func Checkout(c *fiber.Ctx) error {
	return controllers.CheckoutController(c)
}

// ConfirmOrder godoc
// @Summary Confirm order
// @Description Confirm an order and reduce stock (seller only)
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Order ID"
// @Success 200 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /orders/{id}/confirm [put]
func ConfirmOrder(c *fiber.Ctx) error {
	return controllers.ConfirmOrderController(c)
}
