package routes

import (
	"vinyl-api/pkg/adapter/api/handler"
	"vinyl-api/pkg/adapter/api/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {

	healthHandler := handler.NewHealthHandler()
	loginHandler := handler.NewLoginHandler()
	albumHandler := handler.NewAlbumHandler()
	moviesHandler := handler.NewMoviesHandler()

	app.Get("/Health", healthHandler.GetHealth)
	app.Post("/Login", loginHandler.Login)
	//app.Get("/Albums", middleware.Protected(), albumHandler.GetAlbums)
	app.Get("/Albums", middleware.Protected(), albumHandler.GetAlbums)
	app.Post("/Albums", middleware.Protected(), albumHandler.PostAlbums)
	app.Get("/Albums/:id", middleware.Protected(), albumHandler.GetAlbumsByID)
	app.Put("Albums/:id", middleware.Protected(), albumHandler.EditAlbumsByID)
	app.Delete("/Albums/:id", middleware.Protected(), albumHandler.DeleteAlbumsByID)
	app.Get("/Movies", moviesHandler.GetMovies)
}
