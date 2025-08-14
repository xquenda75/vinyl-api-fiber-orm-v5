package db

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

//var db *gorm.DB

var Database = func() (db *gorm.DB) {

	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}

	fmt.Println("URL de conexión: " + os.Getenv("URL_DB"))
	conn, err := gorm.Open(sqlserver.Open(os.Getenv("URL_DB")),
		&gorm.Config{
			NamingStrategy: schema.NamingStrategy{
				SingularTable: false,
				NoLowerCase:   true,
			},
		})
	if err != nil {
		fmt.Println("Error en la conexión")
		fmt.Println(err)
		panic(err)
	} else {
		fmt.Println("Conexión exitosa")
		return conn
	}
}()

/*func Connect() {

	//config := config.GetConfig()
	diverDB := os.Getenv("DRIVER_DB")
	urlDB := os.Getenv("URL_DB")

	fmt.Println("Driver de conexión: " + diverDB)
	fmt.Println("URL de conexión: " + diverDB)
	connString := urlDB

	fmt.Println("Conexion a BD dbVinyl :" + connString)

	//conn, err := sql.Open(diverDB, connString)
	conn, err := gorm.Open(sqlserver.Open(connString), &gorm.Config{})

	if err != nil {
		fmt.Println("Error en la conexión")
		fmt.Println(err)
		panic(err)
	}

	//err = conn.Ping()
	if err != nil {
		fmt.Println("Error en la conexión utilizando Ping ")
		fmt.Println(err)
		panic(err)
	}

	fmt.Println("Conexión exitosa")
	db = conn
}*/

/*func Close() {
	db.Close()
	fmt.Println("Conexión cerrada")
}

func Ping() {

	err := db.Ping()
	if err != nil {
		fmt.Println("Error en la conexión")
		fmt.Println(err)
		panic(err)
	}
	fmt.Println("Conexión exitosa")
}
*/
/*func Query(query string, args ...interface{}) (*sql.Rows, error) {

	rows, err := db.Query(query, args...)

	if err != nil {
		fmt.Println("Error en la consulta")
		fmt.Println(err)
	}

	return rows, err
}

func Exec(query string, args ...interface{}) (sql.Result, error) {

	result, err := db.Exec(query, args...)

	if err != nil {
		fmt.Println("Error en la consulta")
		fmt.Println(err)
	}

	return result, err
}
*/
