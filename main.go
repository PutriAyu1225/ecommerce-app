// @title E-Commerce API
// @version 1.0
// @description This is an E-Commerce API built with Fiber and Swagger
// @host localhost:3000
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and then your JWT token.
package main

import (
	"database/sql"
	"fmt"
	"log"

	"ecommerce-app/config"
	_ "ecommerce-app/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"

	"ecommerce-app/routes"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	// Inisialisasi DB dan Redis
	config.InitDB()
	defer config.DB.Close()
	config.InitRedis()
	defer config.RedisClient.Close()

	// -----------------------------
	// Database migration
	// -----------------------------
	var db *sql.DB
	// var driver *postgres.Postgres
	var migration *migrate.Migrate

	// Ganti ini dengan URL koneksi PostgreSQL
	dbServerUrl := "host=localhost port=5432 user=postgres password=12345ayu dbname=ecommerce_db sslmode=disable"

	db, err := sql.Open("postgres", dbServerUrl)
	if err != nil {
		log.Fatalf("Db open error: %v\n", err)
	}
	defer db.Close()

	var driver database.Driver
	driver, err = postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Db postgres driver error: %v\n", err)
	}

	migration, err = migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		_ = db.Close()
		log.Fatalf("Unable to initiate migration: %v\n", err)
	}

	err = migration.Up()
	if err != nil && err != migrate.ErrNoChange {
		log.Printf("Migration error: %s", err.Error())
	} else {
		fmt.Println("Migration successful")
	}
	// -----------------------------

	// Fiber app
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Routes
	routes.SetupRoutes(app)

	// Swagger docs
	app.Get("/swagger/*", swagger.HandlerDefault)

	log.Fatal(app.Listen(":3000"))
}
