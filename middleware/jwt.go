package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
)

// 🔑 Secret key JWT
var JwtSecret = []byte("your-secret-key")

// ==========================
// ✅ Middleware utama (HARUS pakai token yang valid)
// ==========================
func JWTMiddleware() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: JwtSecret,
		ContextKey: "user",
	})
}

// ==========================
// ✅ Middleware opsional (boleh tanpa token, untuk endpoint publik seperti /products)
// ==========================
func OptionalJWT() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: JwtSecret,
		ContextKey: "user",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			// kalau token invalid / kosong → lanjut aja, dianggap guest
			return c.Next()
		},
	})
}

// ==========================
// 🔹 Ambil user_id dari token
// ==========================
func GetUserIDFromToken(c *fiber.Ctx) string {
	userToken := c.Locals("user")
	if userToken == nil {
		return ""
	}

	user := userToken.(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	// user_id bisa float64 (kalau integer) atau string
	switch v := claims["user_id"].(type) {
	case float64:
		return fmt.Sprintf("%.0f", v)
	case string:
		return v
	default:
		return ""
	}
}

// ==========================
// 🔹 Ambil role dari token (buyer/seller)
// ==========================
func GetUserRoleFromToken(c *fiber.Ctx) string {
	userToken := c.Locals("user")
	if userToken == nil {
		return ""
	}

	user := userToken.(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	role, ok := claims["role"].(string)
	if !ok {
		return ""
	}

	return role
}

// ==========================
// 🔒 Middleware untuk batasi role tertentu
// Contoh: RoleMiddleware("seller")
// ==========================
func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userToken := c.Locals("user")
		if userToken == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing or invalid token",
			})
		}

		user := userToken.(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		role, ok := claims["role"].(string)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid token claims",
			})
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Access denied: insufficient role",
		})
	}
}
