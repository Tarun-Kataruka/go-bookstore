package config

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db *gorm.DB
)

func Connect() {
    d, err := gorm.Open("mysql", "tarun:Tarun22@tcp(127.0.0.1:3306)/bookstore?charset=utf8&parseTime=True&loc=Local")
    if err != nil {
        panic("failed to connect to database: " + err.Error())
    }
	fmt.Println("Connection Opened to Database")
    db = d
}

func GetDB() *gorm.DB {
	return db
}
