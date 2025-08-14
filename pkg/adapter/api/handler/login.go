package handler

import (
	"os"
	"vinyl-api/pkg/domain/model"
	"vinyl-api/pkg/helpers/util"

	"github.com/gofiber/fiber/v2"
)

type LoginHandler struct{}

type ILoginHandler interface {
	Login(ctx *fiber.Ctx) error
}

func NewLoginHandler() ILoginHandler {
	return &LoginHandler{}
}

func (l *LoginHandler) Login(ctx *fiber.Ctx) error {
	var user model.User
	secretKey := os.Getenv("SECRET_KEY")

	if secretKey == "" {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "No se ha definido la clave secreta"})
	}

	if err := ctx.BodyParser(&user); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Request no válido"})
	}

	if user.UserName == "admin" && user.Password == "pass" {
		respToken, err := util.CretateToken(user.UserName, secretKey)
		if err != nil {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "No se pudo crear el token"})
		}

		return ctx.Status(fiber.StatusOK).JSON(respToken)
	}

	return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Usuario o contraseña incorrectos"})
}
