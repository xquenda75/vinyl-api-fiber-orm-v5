package middleware

import (
	"os"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
)

func Protected() fiber.Handler {
	secretKey := []byte(os.Getenv("SECRET_KEY"))
	return jwtware.New(
		jwtware.Config{
			SigningKey:   jwtware.SigningKey{Key: secretKey},
			ErrorHandler: jwtError,
		})
}

func jwtError(ctx *fiber.Ctx, err error) error {

	if err.Error() == "Missing or malformed JWT" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing o malformed JWT"})
	}

	return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired JWT"})
}
