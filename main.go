/*
	TECH STACK: GO
	PACKAGE: Gorm, Gin, Bcrypt, JWT, Godotenv
*/

package main

import (
	"jwt-golang-futurest/controllers"
	"jwt-golang-futurest/initializers"
	"jwt-golang-futurest/middleware"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDb()
	initializers.SyncDatabase()
}

func main() {
	r := gin.Default()

	r.POST("/signup", controllers.SignUp)
	r.POST("/login", controllers.Login)
	r.GET("/validate", middleware.RequireAuth, controllers.Validate)

	r.Run(":8080")
}
