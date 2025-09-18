package main

import (
	"shopping_list/controllers"
	"shopping_list/middlewares"
	"shopping_list/models"

	"github.com/gin-gonic/gin"
)

func main() {

	models.ConnectDatabase()

	r := gin.Default()

	public := r.Group("/api")

	public.POST("/register", controllers.Register)
	public.POST("/login", controllers.Login)

	private := r.Group("/api/private")
	private.Use(middlewares.JwtAuthMiddleware())
	private.GET("/me", controllers.Me)

	r.Run(":8080")

}
