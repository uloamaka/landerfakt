package services

import (
	"log"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/landerfakt/app/cache"
	"github.com/landerfakt/app/models"
	"github.com/landerfakt/app/utility"
	"github.com/landerfakt/app/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	restCountriesURL = "https://restcountries.com/v2/all?fields=name,capital,region,population,flag,currencies"
	exchangeAPIURL   = "https://open.er-api.com/v6/latest/USD"
)

// API models
type CountryAPI struct {
	Name       string `json:"name"`
	Capital    string `json:"capital"`
	Region     string `json:"region"`
	Population int64  `json:"population"`
	Flag       string `json:"flag"`
	Currencies []struct {
		Code string `json:"code"`
	} `json:"currencies"`
}

type ExchangeAPI struct {
	Rates map[string]float64 `json:"rates"`
}

type StatusResponse struct {
	TotalCountries  int    `json:"total_countries"`
	LastRefreshedAt string `json:"last_refreshed_at"`
}

func getCountryData(externalURL string) ([]CountryAPI, error) {
	var cached []CountryAPI
	found, err := cache.GetCache("country_data", &cached)
	if err != nil {
		return nil, err
	}
	if found {
		return cached, nil
	}

	var countries []CountryAPI
	if err := utils.FetchData(externalURL, &countries); err != nil {
		return nil, err
	}
	_ = cache.SetCache("country_data", countries, 10*time.Minute)
	return countries, nil
}

// Get exchange rates from cache or API
func getExchangeData(externalURL string) (ExchangeAPI, error) {
	var exchangeData ExchangeAPI

	found, err := cache.GetCache("exchange_data", &exchangeData)
	if err != nil {
		return ExchangeAPI{}, err
	}
	if found {
		return exchangeData, nil
	}

	if err := utils.FetchData(externalURL, &exchangeData); err != nil {
		return ExchangeAPI{}, err
	}

	_ = cache.SetCache("exchange_data", exchangeData, 10*time.Minute)
	return exchangeData, nil
}

// calcEstimatedGdp generates a random estimated GDP based on population and exchange rate
func calcEstimatedGdp(population int64, exchangeRate float64) float64 {
	if exchangeRate == 0 {
		return 0
	}
	return float64(population) * float64(rand.Intn(1000)+1000) / exchangeRate
}

// RefreshCountries updates or inserts country records with the latest data
func RefreshCountries(db *gorm.DB) error {
	countries, err := getCountryData(restCountriesURL)
	if err != nil {
		return utils.NewServiceError("External data source unavailable", "Could not fetch data from Country API")
	}

	exchangeData, err := getExchangeData(exchangeAPIURL)
	if err != nil {
		return utils.NewServiceError("External data source unavailable", "Could not fetch data from Exchange API")
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	summaryData := make([]utility.Country, 0, len(countries))

	// Limit concurrency (avoid overwhelming DB)
	numWorkers := runtime.NumCPU() * 2
	sem := make(chan struct{}, numWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, c := range countries {
		wg.Add(1)
		sem <- struct{}{}
		go func(c CountryAPI) {
			defer wg.Done()
			defer func() { <-sem }()

			name := strings.TrimSpace(c.Name)
			population := c.Population
			var currencyCode *string
			var exchangeRate *float64
			var estimatedGdp *float64

			if len(c.Currencies) > 0 {
				code := c.Currencies[0].Code
				if code != "" {
					currencyCode = &code
					if rate, ok := exchangeData.Rates[code]; ok {
						exchangeRate = &rate
						gdp := calcEstimatedGdp(population, rate)
						estimatedGdp = &gdp
					}
				}
			}
			if estimatedGdp == nil {
				g := float64(0)
				estimatedGdp = &g
			}

			countryModel := models.Country{
				Name:            name,
				Capital:         c.Capital,
				Region:          c.Region,
				Population:      population,
				CurrencyCode:    currencyCode,
				ExchangeRate:    exchangeRate,
				EstimatedGDP:    estimatedGdp,
				FlagURL:         c.Flag,
				LastRefreshedAt: now,
			}

			if err := db.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "name"}},
				UpdateAll: true,
			}).Create(&countryModel).Error; err != nil {
				log.Printf("DB upsert failed for %s: %v", name, err)
				return
			}

			mu.Lock()
			summaryData = append(summaryData, utility.Country{Name: name, GDP: *estimatedGdp})
			mu.Unlock()
		}(c)
	}

	wg.Wait()

	if err := os.MkdirAll("cache", 0755); err != nil {
		log.Printf("failed to create cache directory: %v", err)
	}

	if err := utility.GenerateSummaryImage(summaryData, "cache/summary.png", time.Now()); err != nil {
		log.Printf("failed to generate summary image: %v", err)
	}

	return nil
}

func GetCountries(db *gorm.DB, region, currency, sort string) ([]models.Country, error) {
	var countries []models.Country

	query := db.Model(&models.Country{})

	// Apply filters
	if region != "" {
		query = query.Where("LOWER(region) = ?", strings.ToLower(region))
	}

	if currency != "" {
		query = query.Where("LOWER(currency_code) = ?", strings.ToLower(currency))
	}

	// Apply sorting
	switch strings.ToLower(sort) {
	case "gdp_asc":
		query = query.Order("estimated_gdp ASC")
	case "gdp_desc":
		query = query.Order("estimated_gdp DESC")
	case "population_asc":
		query = query.Order("population ASC")
	case "population_desc":
		query = query.Order("population DESC")
	default:
		query = query.Order("name ASC") // default sort
	}

	if err := query.Find(&countries).Error; err != nil {
		return nil, err
	}

	return countries, nil
}

func GetCountryByName(db *gorm.DB, name string) (*models.Country, error) {
	var country models.Country

	err := db.Where("LOWER(name) = ?", strings.ToLower(name)).First(&country).Error
	if err != nil {
		return nil, err
	}

	return &country, nil
}

func DeleteCountryByName(db *gorm.DB, name string) error {
	// Normalize name for case-insensitive lookup
	lowerName := strings.ToLower(name)

	// Delete from database
	result := db.Where("LOWER(name) = ?", lowerName).Delete(&models.Country{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	// Try to delete from cache if exists
	_ = cache.DeleteCache("country_data")

	return nil
}

func GetStatus(db *gorm.DB) (StatusResponse, error) {
	var count int64
	var lastRefreshed string

	if err := db.Model(&models.Country{}).Count(&count).Error; err != nil {
		return StatusResponse{}, err
	}

	if err := db.Model(&models.Country{}).
		Select("MAX(last_refreshed_at)").
		Scan(&lastRefreshed).Error; err != nil {
		return StatusResponse{}, err
	}

	return StatusResponse{
		TotalCountries:  int(count),
		LastRefreshedAt: lastRefreshed,
	}, nil
}
