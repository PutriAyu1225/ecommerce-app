package controllers

import (
	"database/sql"
	"ecommerce-app/config"
	"ecommerce-app/middleware"
	"ecommerce-app/models"
	"github.com/gofiber/fiber/v2"
	"strconv"
)

// =======================
// CONTROLLER FUNCTIONS
// =======================

func GetOrdersController(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)
	var rows *sql.Rows
	var err error

	var role string
	config.DB.QueryRow("SELECT role FROM users WHERE id=$1", userID).Scan(&role)

	if role == "seller" {
		rows, err = config.DB.Query(`
			SELECT DISTINCT o.id, o.user_id, o.total, o.status
			FROM orders o
			JOIN order_items oi ON o.id = oi.order_id
			JOIN products p ON oi.product_id = p.id
			WHERE p.seller_id=$1
		`, userID)
	} else {
		rows, err = config.DB.Query(`
			SELECT id, user_id, total, status
			FROM orders
			WHERE user_id=$1
		`, userID)
	}

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch orders"})
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Total, &o.Status); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Error reading order data"})
		}
		orders = append(orders, o)
	}

	return c.JSON(orders)
}

func CheckoutController(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)

	rows, err := config.DB.Query(`
		SELECT c.product_id, c.quantity, p.price, p.seller_id
		FROM carts c
		JOIN products p ON c.product_id = p.id
		WHERE c.user_id=$1
	`, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch cart"})
	}
	defer rows.Close()

	type CartItem struct {
		ProductID int
		Quantity  int
		Price     float64
		SellerID  string
	}

	itemsBySeller := make(map[string][]CartItem)

	for rows.Next() {
		var item CartItem
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price, &item.SellerID); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Error reading cart data"})
		}
		itemsBySeller[item.SellerID] = append(itemsBySeller[item.SellerID], item)
	}

	if len(itemsBySeller) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Cart is empty"})
	}

	var createdOrders []map[string]interface{}

	for sellerID, items := range itemsBySeller {
		var total float64
		for _, i := range items {
			total += i.Price * float64(i.Quantity)
		}

		var orderID int
		err = config.DB.QueryRow(`
			INSERT INTO orders (user_id, total, status)
			VALUES ($1, $2, 'pending')
			RETURNING id
		`, userID, total).Scan(&orderID)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not create order"})
		}

		for _, i := range items {
			_, err = config.DB.Exec(`
				INSERT INTO order_items (order_id, product_id, quantity, price)
				VALUES ($1, $2, $3, $4)
			`, orderID, i.ProductID, i.Quantity, i.Price)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Could not create order items"})
			}
		}

		createdOrders = append(createdOrders, fiber.Map{
			"seller_id": sellerID,
			"order_id":  orderID,
			"total":     total,
		})
	}

	_, err = config.DB.Exec("DELETE FROM carts WHERE user_id=$1", userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not clear cart"})
	}

	return c.JSON(fiber.Map{
		"message": "Orders created per seller",
		"orders":  createdOrders,
	})
}

func ConfirmOrderController(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromToken(c)
	role := middleware.GetUserRoleFromToken(c)
	orderID, _ := strconv.Atoi(c.Params("id"))

	if role != "seller" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Only sellers can confirm orders",
		})
	}

	rows, err := config.DB.Query(`
		SELECT oi.product_id, oi.quantity
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1 AND p.seller_id = $2
	`, orderID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch order items"})
	}
	defer rows.Close()

	var items []map[string]int
	for rows.Next() {
		var productID, quantity int
		if err := rows.Scan(&productID, &quantity); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Error reading order items"})
		}
		items = append(items, map[string]int{
			"product_id": productID,
			"quantity":   quantity,
		})
	}

	if len(items) == 0 {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "You are not authorized to confirm this order",
		})
	}

	for _, item := range items {
		_, err = config.DB.Exec(`
			UPDATE products
			SET stock = stock - $1
			WHERE id = $2 AND stock >= $1
		`, item["quantity"], item["product_id"])
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not update stock"})
		}
	}

	_, err = config.DB.Exec(`
		UPDATE orders
		SET status = 'confirmed'
		WHERE id = $1
		  AND NOT EXISTS (
			  SELECT 1 FROM order_items oi
			  JOIN products p ON oi.product_id = p.id
			  WHERE oi.order_id = $1 AND p.seller_id != $2
		  )
	`, orderID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not confirm order"})
	}

	return c.JSON(fiber.Map{"message": "Order confirmed"})
}
