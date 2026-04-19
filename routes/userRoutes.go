package routes

import (
	"auth_user/controllers"
	"auth_user/middleware"
	"auth_user/services"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	userService := services.NewUserServices()
	userController := controllers.NewUserController(userService)

	r.POST("/register", userController.Register)
	r.POST("/login", userController.Login)
	r.POST("/refresh", userController.RefreshToken)
	r.GET("/profile", middleware.AuthMiddleware(), userController.MyProfile)
	r.PUT("/profile", middleware.AuthMiddleware(), userController.UpdateProfile)
	r.POST("/logout", middleware.AuthMiddleware(), userController.Logout)
}
