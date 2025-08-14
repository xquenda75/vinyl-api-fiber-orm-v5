package config

import (
	"fmt"
	"vinyl-api/pkg/adapter/api/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func ConfigAdapter() {

	app := fiber.New()

	logrus.Info("Inicia SetRoutes")
	routes.SetupRoutes(app)
	logrus.Info("Termina SetRoutes")
	logrus.Info("Server Listen port 3001..!")
	if err := app.Listen(":3001"); err != nil {
		fmt.Println("Error: ", err)
	}
}
