package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/landerfakt/cache"
	"github.com/landerfakt/controllers"
	"github.com/landerfakt/models"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found! Proceeding with default.")
	}

	models.InitDB()
	cache.InitRedis()

	router := gin.Default()

	router.POST("/countries/refresh", controllers.RefreshCountriesHandler)
	router.GET("/countries", controllers.GetCountriesHandler)
	router.GET("/countries/:name", controllers.GetCountryByNameHandler)
	router.DELETE("/countries/:name", controllers.DeleteCountryByNameHandler)
	router.GET("/status", controllers.GetStatusHandler)
	router.GET("/countries/image", controllers.GetSummaryImageHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	router.Run(":" + port)
}
