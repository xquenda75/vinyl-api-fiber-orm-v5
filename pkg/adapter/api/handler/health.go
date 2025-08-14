package handler

import "github.com/gofiber/fiber/v2"

type HealthHandler struct{}

type IHealthHandler interface {
	GetHealth(ctx *fiber.Ctx) error
}

func NewHealthHandler() IHealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) GetHealth(ctx *fiber.Ctx) error {
	return ctx.JSON(fiber.Map{"Status": "Ok"})
}
