package initializers

import (
	"jwt-golang-futurest/models"
)

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
}