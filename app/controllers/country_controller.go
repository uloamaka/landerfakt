package controllers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/landerfakt/app/models"
	"github.com/landerfakt/app/services"
	"github.com/landerfakt/app/utils"
	"gorm.io/gorm"
)

func RefreshCountriesHandler(c *gin.Context) {
	err := services.RefreshCountries(models.DB)
	if err != nil {
		switch e := err.(type) {
		case *utils.ServiceError:
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   e.Message,
				"details": e.Details,
			})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Countries refreshed successfully"})
}


func GetCountriesHandler(c *gin.Context) {
	db := models.DB

	region := c.Query("region")
	currency := c.Query("currency")
	sortParam := c.Query("sort")

	countries, err := services.GetCountries(db, region, currency, sortParam)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.NewServiceError("Country not found", ""))
			return
		}
		c.JSON(http.StatusInternalServerError, utils.NewServiceError("Internal server error", ""))
		return
	}

	c.JSON(http.StatusOK, countries)
}

func GetCountryByNameHandler(c *gin.Context) {
	db := models.DB
	name := c.Param("name")

	if name == "" {
		c.JSON(http.StatusBadRequest, utils.NewServiceError(
			"Country name is required",
			"",
		))
		return
	}

	country, err := services.GetCountryByName(db, name)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.NewServiceError(
				"Country not found",
				"",
			))
			return
		}

		c.JSON(http.StatusInternalServerError, utils.NewServiceError(
			"Internal server error",
			"",
		))
		return
	}

	c.JSON(http.StatusOK, country)
}

func DeleteCountryByNameHandler(c *gin.Context) {
	db := models.DB
	name := c.Param("name")

	if name == "" {
		c.JSON(http.StatusBadRequest, utils.NewServiceError(
			"Country name is required",
			"",
		))
		return
	}

	err := services.DeleteCountryByName(db, name)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.NewServiceError(
				"Country not found",
				"",
			))
			return
		}

		c.JSON(http.StatusInternalServerError, utils.NewServiceError(
			"Internal server error",
			"",
		))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func GetStatusHandler(c *gin.Context) {
	db := models.DB

	status, err := services.GetStatus(db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewServiceError(
			"Internal server error",
			"",
		))
		return
	}

	c.JSON(http.StatusOK, status)
}

func GetSummaryImageHandler(c *gin.Context) {
	imagePath := "cache/summary.png"

	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, utils.NewServiceError(
			"Summary image not found",
			"",
		))
		return
	}

	c.File(imagePath)
}
