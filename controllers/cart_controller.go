package controllers

import (
	// "database/sql"
	"ecommerce-app/config"
	"ecommerce-app/models"
)

// GetCartController retrieves cart items for a specific user
func GetCartController(userID string) ([]map[string]interface{}, error) {
	rows, err := config.DB.Query(`
		SELECT c.id, c.product_id, p.name, c.quantity, p.price
		FROM carts c
		JOIN products p ON c.product_id = p.id
		WHERE c.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cart []map[string]interface{}
	for rows.Next() {
		var id, productID, quantity int
		var name string
		var price float64
		if err := rows.Scan(&id, &productID, &name, &quantity, &price); err != nil {
			return nil, err
		}
		cart = append(cart, map[string]interface{}{
			"id":         id,
			"product_id": productID,
			"name":       name,
			"quantity":   quantity,
			"price":      price,
		})
	}
	return cart, nil
}

// AddToCartController adds a product to the user's cart
func AddToCartController(cart models.Cart) error {
	_, err := config.DB.Exec(`
		INSERT INTO carts (user_id, product_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, product_id)
		DO UPDATE SET quantity = carts.quantity + $3
	`, cart.UserID, cart.ProductID, cart.Quantity)
	return err
}
