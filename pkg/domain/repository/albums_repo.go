package repository

import (
	"fmt"
	"vinyl-api/pkg/domain/model"
	"vinyl-api/pkg/infra/db"
)

type Albums []model.Album

func GetAlbums() Albums {
	albums := Albums{}
	db.Database.Find(&albums)
	return albums
}

func InsertAlbum(albums model.Album) error {
	result := db.Database.Create(&albums)
	fmt.Println("Album insertado correctamente")
	return result.Error
}

func GetAlbumsByID(id int32) (bool, model.Album) {
	albums := Albums{}
	db.Database.First(&albums, id)

	if len(albums) > 0 {
		return true, albums[0]
	}

	return false, model.Album{}
}

func DeleteAlbumsByID(id int32) {

	db.Database.Delete(&model.Album{}, id)
	fmt.Println("Album eliminado correctamente")
}

func EditAlbumsByID(id int32, album model.Album) {

	album.ID = id
	db.Database.Save(&album)
	fmt.Println("Album editado correctamente")
}
