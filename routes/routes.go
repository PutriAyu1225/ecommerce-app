// package routes

// import (
// 	"ecommerce-app/handlers"
// 	"ecommerce-app/middleware"
// 	"github.com/gofiber/fiber/v2"
// )

// func SetupRoutes(app *fiber.App) {
// 	// ======================
// 	// 🔐 Auth routes
// 	// ======================
// 	app.Post("/auth/login", handlers.Login)
// 	app.Post("/auth/register", handlers.Register)
// 	app.Get("/auth/me", middleware.JWTMiddleware(), handlers.GetMe)

// 	// ======================
// 	// 🛍️ Product routes
// 	// ======================
// 	// Buyer / guest → bisa lihat semua produk
// 	// Seller → hanya lihat produk miliknya sendiri
// 	app.Get("/products", middleware.OptionalJWT(), handlers.GetProducts)

// 	// Seller → CRUD produk sendiri
// 	app.Post("/products", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), handlers.CreateProduct)
// 	app.Put("/products/:id", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), handlers.UpdateProduct)
// 	app.Delete("/products/:id", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), handlers.DeleteProduct)

// 	// ======================
// 	// 🛒 Cart routes
// 	// ======================
// 	// hanya user (pembeli) yang bisa akses cart
// 	app.Get("/cart", middleware.JWTMiddleware(), middleware.RoleMiddleware("user"), handlers.GetCart)
// 	app.Post("/cart", middleware.JWTMiddleware(), middleware.RoleMiddleware("user"), handlers.AddToCart)

// 	// ======================
// 	// 📦 Order routes
// 	// ======================
// 	app.Get("/orders", middleware.JWTMiddleware(), handlers.GetOrders)
// 	app.Post("/orders/checkout", middleware.JWTMiddleware(), handlers.Checkout)
// 	app.Put("/orders/:id/confirm", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), handlers.ConfirmOrder)

// 	// ======================
// 	// 📋 Order Item routes
// 	// ======================
// 	app.Get("/orders/:order_id/items", middleware.JWTMiddleware(), handlers.GetOrderItems)
// }
package routes

import (
	 "ecommerce-app/handlers/http"
	"ecommerce-app/middleware"
	"github.com/gofiber/fiber/v2"
)

// SetupRoutes initializes all API endpoints
func SetupRoutes(app *fiber.App) {

	// ======================
	// 🔐 Auth routes
	// ======================
	auth := app.Group("/auth")
	auth.Post("/login", http.Login)
	auth.Post("/register", http.Register)
	auth.Get("/me", middleware.JWTMiddleware(), http.GetMe)

	// ======================
	// 🛍️ Product routes
	// ======================
	product := app.Group("/products")
	// Buyer / guest → bisa lihat semua produk
	product.Get("/", middleware.OptionalJWT(), http.GetProducts)
	// Seller → CRUD produk sendiri
	product.Post("/", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), http.CreateProduct)
	product.Put("/:id", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), http.UpdateProduct)
	product.Delete("/:id", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), http.DeleteProduct)

	// ======================
	// 🛒 Cart routes
	// ======================
	cart := app.Group("/cart")
	// hanya user (pembeli) yang bisa akses cart
	cart.Get("/", middleware.JWTMiddleware(), middleware.RoleMiddleware("user"), http.GetCart)
	cart.Post("/", middleware.JWTMiddleware(), middleware.RoleMiddleware("user"), http.AddToCart)

	// ======================
	// 📦 Order routes
	// ======================
	order := app.Group("/orders")
	order.Get("/", middleware.JWTMiddleware(), http.GetOrders)
	order.Post("/checkout", middleware.JWTMiddleware(), http.Checkout)
	order.Put("/:id/confirm", middleware.JWTMiddleware(), middleware.RoleMiddleware("seller"), http.ConfirmOrder)

	// ======================
	// 📋 Order Item routes
	// ======================
	orderItems := app.Group("/orders/:order_id/items")
	orderItems.Get("/", middleware.JWTMiddleware(), http.GetOrderItems)
}
