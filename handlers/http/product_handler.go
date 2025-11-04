package http

import (
	"ecommerce-app/controllers"
	"ecommerce-app/middleware"
	"ecommerce-app/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// GetProducts godoc
// @Summary Get all products
// @Description Buyer/guest sees all products, Seller sees only their own
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Product
// @Failure 500 {object} map[string]string
// @Router /products [get]
func GetProducts(c *fiber.Ctx) error {
	role := middleware.GetUserRoleFromToken(c)
	userID := middleware.GetUserIDFromToken(c)

	products, err := controllers.GetProductsController(role, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(products)
}

// CreateProduct godoc
// @Summary Create a product
// @Description Create a new product (seller only)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product body models.Product true "Product data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products [post]
func CreateProduct(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)
	var product models.Product

	if err := c.BodyParser(&product); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}
	product.SellerID = userID

	err := controllers.CreateProductController(product)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create product"})
	}

	return c.JSON(fiber.Map{"message": "Product created"})
}

// UpdateProduct godoc
// @Summary Update a product
// @Description Update an existing product (seller only)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Param product body models.Product true "Updated product data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products/{id} [put]
func UpdateProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid product ID"})
	}

	userID := middleware.GetUserIDFromToken(c)

	var product models.Product
	if err := c.BodyParser(&product); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	rowsAffected, err := controllers.UpdateProductController(id, userID, product)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update product"})
	}

	if rowsAffected == 0 {
		return c.Status(403).JSON(fiber.Map{"error": "You are not allowed to edit this product"})
	}

	return c.JSON(fiber.Map{"message": "Product updated successfully"})
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description delete a product (seller only)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products/{id} [delete]
func DeleteProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid product ID"})
	}

	userID := middleware.GetUserIDFromToken(c)
	rowsAffected, err := controllers.DeleteProductController(id, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not delete product"})
	}

	if rowsAffected == 0 {
		return c.Status(403).JSON(fiber.Map{"error": "You are not allowed to delete this product or it has already been deleted"})
	}

	return c.JSON(fiber.Map{"message": "Product deleted successfully"})
}
