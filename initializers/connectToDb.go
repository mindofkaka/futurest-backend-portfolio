package initializers

import (
  "gorm.io/driver/sqlite" 
  "gorm.io/gorm"
  "log"
)

var DB *gorm.DB

func ConnectToDb() {
	var err error
	DB, err = gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database!")
	}
	log.Println("Connected to database successfully")
}