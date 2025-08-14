package main

import (
	"fmt"
	"os"
	"vinyl-api/pkg/adapter/config"
	_ "vinyl-api/pkg/log"

	//"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {

	logrus.Info("Inicializando App")
	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}
	nombreApp := os.Getenv("APP_NAME")
	fmt.Println(nombreApp)

	logrus.Info("Inicializando ConfigAdapter")
	config.ConfigAdapter()
}
