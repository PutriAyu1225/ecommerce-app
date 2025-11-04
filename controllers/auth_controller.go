package controllers

import (
	"ecommerce-app/config"
	"ecommerce-app/middleware"
	"ecommerce-app/models"
	"ecommerce-app/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"time"
)

// =======================
//  LOGIN CONTROLLER
// =======================
func Login(req models.LoginRequest) (map[string]string, error) {
	var dbUser models.User
	err := config.DB.QueryRow(
		"SELECT id, username, password, role FROM users WHERE username=$1",
		req.Username,
	).Scan(&dbUser.ID, &dbUser.Username, &dbUser.Password, &dbUser.Role)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(req.Password, dbUser.Password) {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}

	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["user_id"] = dbUser.ID
	claims["role"] = dbUser.Role
	claims["exp"] = time.Now().Add(time.Hour * 72).Unix()

	t, err := token.SignedString(middleware.JwtSecret)
	if err != nil {
		return nil, err
	}

	return map[string]string{"token": t}, nil
}

// =======================
//  REGISTER CONTROLLER
// =======================
func Register(req models.User) error {
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	_, err = config.DB.Exec(
		"INSERT INTO users (username, password, email, role) VALUES ($1, $2, $3, $4)",
		req.Username, hashedPassword, req.Email, req.Role,
	)
	return err
}

// =======================
//  GET CURRENT USER CONTROLLER
// =======================
func GetMe(c *fiber.Ctx) (models.User, error) {
	userID := middleware.GetUserIDFromToken(c)
	var user models.User

	err := config.DB.QueryRow(
		"SELECT id, username, email, role FROM users WHERE id=$1",
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Role)

	return user, err
}
