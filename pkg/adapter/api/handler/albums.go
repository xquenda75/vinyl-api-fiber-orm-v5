package handler

import (
	"strconv"
	"vinyl-api/pkg/domain/model"
	"vinyl-api/pkg/domain/repository"

	"github.com/gofiber/fiber/v2"
)

type AlbumsHandler struct{}

type IAlbumHandler interface {
	GetAlbums(ctx *fiber.Ctx) error
	PostAlbums(ctx *fiber.Ctx) error
	GetAlbumsByID(ctx *fiber.Ctx) error
	DeleteAlbumsByID(ctx *fiber.Ctx) error
	EditAlbumsByID(ctx *fiber.Ctx) error
}

func NewAlbumHandler() IAlbumHandler {
	return &AlbumsHandler{}
}

func (a *AlbumsHandler) GetAlbums(ctx *fiber.Ctx) error {
	albums := repository.GetAlbums()
	return ctx.Status(fiber.StatusOK).JSON(albums)
}

func (a *AlbumsHandler) PostAlbums(ctx *fiber.Ctx) error {
	newalbum := model.Album{}
	if err := ctx.BodyParser(&newalbum); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Request no válido"})
	}
	repository.InsertAlbum(newalbum)

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Album creado correctamente"})
}

func (a *AlbumsHandler) GetAlbumsByID(ctx *fiber.Ctx) error {
	id, _ := strconv.Atoi(ctx.Params("id"))
	if bExist, album := repository.GetAlbumsByID(int32(id)); bExist {
		return ctx.Status(fiber.StatusOK).JSON(album)
	}
	return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Album no encontrado"})
}

func (a *AlbumsHandler) DeleteAlbumsByID(ctx *fiber.Ctx) error {
	id, _ := strconv.Atoi(ctx.Params("id"))
	if bExist, _ := repository.GetAlbumsByID(int32(id)); bExist {
		repository.DeleteAlbumsByID(int32(id))
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Album eliminado correctamente"})
	} else {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Album no encontrado"})
	}
}

func (a *AlbumsHandler) EditAlbumsByID(ctx *fiber.Ctx) error {

	id, _ := strconv.Atoi(ctx.Params("id"))
	editalbum := model.Album{}

	if bExist, _ := repository.GetAlbumsByID(int32(id)); !bExist {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "El id del album a editar no existe"})
	}

	if err := ctx.BodyParser(&editalbum); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "La estructura de la solicitud no es correcta"})
	}

	repository.EditAlbumsByID(int32(id), editalbum)
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Se edito correctamente el Album"})
}
