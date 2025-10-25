package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/landerfakt/app/cache"
	"github.com/landerfakt/app/models"
)


func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found! Proceeding with default.")
	}
    
	models.InitDB()
	cache.InitRedis()

	router := gin.Default()

	// router.POST("/countries/refresh", _)
	// router.GET("/countries", _)
	// router.GET("/countries/:name", _)
	// router.DELETE("/countries/:name", _)
	// router.GET("/status", _)
	// router.GET("/countries/image", _)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	router.Run(":" + port)
}