package controllers

import (
	"database/sql"
	"ecommerce-app/config"
	"ecommerce-app/models"
	"time"
	// "strconv"
)

func GetProductsController(role, userID string) ([]models.Product, error) {
	var rows *sql.Rows
	var err error

	if role == "seller" && userID != "" {
		rows, err = config.DB.Query(`
			SELECT id, name, description, price, stock, seller_id
			FROM products
			WHERE seller_id = $1 AND is_deleted = FALSE
		`, userID)
	} else {
		rows, err = config.DB.Query(`
			SELECT id, name, description, price, stock, seller_id
			FROM products
			WHERE is_deleted = FALSE
		`)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.SellerID); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func CreateProductController(product models.Product) error {
	_, err := config.DB.Exec(`
		INSERT INTO products (name, description, price, stock, seller_id)
		VALUES ($1, $2, $3, $4, $5)
	`, product.Name, product.Description, product.Price, product.Stock, product.SellerID)
	return err
}

func UpdateProductController(id int, userID string, product models.Product) (int64, error) {
	result, err := config.DB.Exec(`
		UPDATE products
		SET name=$1, description=$2, price=$3, stock=$4
		WHERE id=$5 AND seller_id=$6
	`, product.Name, product.Description, product.Price, product.Stock, id, userID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func DeleteProductController(id int, userID string) (int64, error) {
	result, err := config.DB.Exec(`
		UPDATE products
		SET is_deleted = TRUE, deleted_at = $3
		WHERE id = $1 AND seller_id = $2 AND is_deleted = FALSE
	`, id, userID, time.Now())
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
