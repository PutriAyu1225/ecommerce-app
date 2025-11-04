package config

import (
    "database/sql"
    "log"

    _ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
    var err error
    DB, err = sql.Open("postgres", "user=postgres password=12345ayu dbname=ecommerce_db sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    if err = DB.Ping(); err != nil {
        log.Fatal(err)
    }
}
// // func RunMigrations() {
// //     // Users table
// //     _, err := DB.Exec(`
// //         CREATE EXTENSION IF NOT EXISTS "pgcrypto";

// //         CREATE TABLE IF NOT EXISTS users (
// //             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
// //             username VARCHAR(255) UNIQUE NOT NULL,
// // 			email VARCHAR(255) UNIQUE NOT NULL,
// //             password VARCHAR(255) NOT NULL,
// //             role VARCHAR(50) NOT NULL CHECK (role IN ('user', 'seller')),
// //             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// //             updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// //         );
// //     `)
// //     if err != nil {
// //         log.Fatal("Error creating users table:", err)
// //     }

// //     // Products table
// //     _, err = DB.Exec(`
// //         CREATE TABLE IF NOT EXISTS products (
// //             id SERIAL PRIMARY KEY,
// //             name VARCHAR(255) NOT NULL,
// //             description TEXT,
// //             price DECIMAL(10,2) NOT NULL,
// //             stock INT NOT NULL,
// //             seller_id UUID REFERENCES users(id) ON DELETE CASCADE,
// //             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// //         );
// //     `)
// //     if err != nil {
// //         log.Fatal("Error creating products table:", err)
// //     }

// //     // Carts table
// //     _, err = DB.Exec(`
// //         CREATE TABLE IF NOT EXISTS carts (
// //             id SERIAL PRIMARY KEY,
// //             user_id UUID REFERENCES users(id) ON DELETE CASCADE,
// //             product_id INT REFERENCES products(id) ON DELETE CASCADE,
// //             quantity INT NOT NULL,
// //             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// //             UNIQUE(user_id, product_id)
// //         );
// //     `)
// //     if err != nil {
// //         log.Fatal("Error creating carts table:", err)
// //     }

// //     // Orders table
// //     _, err = DB.Exec(`
// //         CREATE TABLE IF NOT EXISTS orders (
// //             id SERIAL PRIMARY KEY,
// //             user_id UUID REFERENCES users(id) ON DELETE CASCADE,
// //             total DECIMAL(10,2) NOT NULL,
// //             status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'shipped')),
// //             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// //         );
// //     `)
// //     if err != nil {
// //         log.Fatal("Error creating orders table:", err)
// //     }

// //     // Order_items table
// //     _, err = DB.Exec(`
// //         CREATE TABLE IF NOT EXISTS order_items (
// //             id SERIAL PRIMARY KEY,
// //             order_id INT REFERENCES orders(id) ON DELETE CASCADE,
// //             product_id INT REFERENCES products(id) ON DELETE CASCADE,
// //             quantity INT NOT NULL,
// //             price DECIMAL(10,2) NOT NULL
// //         );
// //     `)
// //     if err != nil {
// //         log.Fatal("Error creating order_items table:", err)
// //     }

// //     log.Println("Migrations run successfully!")
// // }