package main

import (
	"log"
	"myginapp/config"
	"myginapp/database"
	models_user "myginapp/models/user"
	"myginapp/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	//Load config
	config.LoadConfig()

	//Conect DB
	database.Connect()

	if err := database.DB.AutoMigrate(&models_user.User{}); err != nil {
		log.Fatal(" Failed to migrate:", err)
	}
	log.Println(" Migration completed")

	// สร้าง router
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r)

	// Run server
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
