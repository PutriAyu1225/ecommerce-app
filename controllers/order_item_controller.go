package controllers

import (
	"database/sql"
	"ecommerce-app/config"
	"ecommerce-app/middleware"
	"github.com/gofiber/fiber/v2"
	"strconv"
)

func GetOrderItemsController(c *fiber.Ctx) (int, interface{}) {
	userID := middleware.GetUserIDFromToken(c)
	orderID, _ := strconv.Atoi(c.Params("order_id"))

	var role string
	config.DB.QueryRow("SELECT role FROM users WHERE id=$1", userID).Scan(&role)

	var rows *sql.Rows
	var err error
	if role == "seller" {
		rows, err = config.DB.Query(`
			SELECT oi.id, oi.product_id, p.name, oi.quantity, oi.price
			FROM order_items oi
			JOIN products p ON oi.product_id = p.id
			WHERE oi.order_id=$1 AND p.seller_id=$2`, orderID, userID)
	} else {
		rows, err = config.DB.Query(`
			SELECT oi.id, oi.product_id, p.name, oi.quantity, oi.price
			FROM order_items oi
			JOIN products p ON oi.product_id = p.id
			JOIN orders o ON oi.order_id = o.id
			WHERE oi.order_id=$1 AND o.user_id=$2`, orderID, userID)
	}

	if err != nil {
		return fiber.StatusInternalServerError, fiber.Map{"error": "Could not fetch order items"}
	}
	defer rows.Close()

	var items []map[string]interface{}
	for rows.Next() {
		var id, productID, quantity int
		var name string
		var price float64
		rows.Scan(&id, &productID, &name, &quantity, &price)
		items = append(items, map[string]interface{}{
			"id":         id,
			"product_id": productID,
			"name":       name,
			"quantity":   quantity,
			"price":      price,
		})
	}
	return fiber.StatusOK, items
}
