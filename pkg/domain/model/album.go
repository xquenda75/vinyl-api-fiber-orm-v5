package model

type Album struct {
	ID     int32   `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

/*
type Album struct {
	gorm.Model
	ID     int32   `json:"id" gorm:"primaryKey"`
	Title  string  `json:"title" gorm:"string"`
	Artist string  `json:"artist" gorm:"string"`
	Price  float64 `json:"price" gorm:"float"`
}
type Album struct {
	ID     int32
	Title  string
	Artist string
	Price  float64
}
*/
