package handler

import "github.com/gofiber/fiber/v2"

type MoviesHandler struct {
}

type Movies struct {
	Title  string
	Actors []string
}

type IMoviesHandler interface {
	GetMovies(ctx *fiber.Ctx) error
}

func NewMoviesHandler() IMoviesHandler {
	return &MoviesHandler{}
}

func (m *MoviesHandler) GetMovies(ctx *fiber.Ctx) error {
	//movies := Movies[]{"Wonka"}
	movies := []Movies{}

	movies = append(movies, Movies{"Wonka", []string{"Timothée Chalamet", "Keegan-Michael Key", "Olivia DeJonge"}})
	movies = append(movies, Movies{"The Matrix", []string{"Keanu Reeves", "Carrie-Anne Moss", "Laurence Fishburne"}})

	return ctx.Status(fiber.StatusOK).JSON(movies)

}
