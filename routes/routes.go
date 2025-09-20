package routes

import (
	"myginapp/controllers/auth"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/login", auth.Login)
		api.POST("/register", auth.Register)
	}
}
