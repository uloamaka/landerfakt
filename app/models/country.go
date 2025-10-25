package models

import "time"

type Country struct {
	ID             uint      `gorm:"primaryKey"`
	Name           string
	Capital        string
	Region         string
	Population     int64
	CurrencyCode   *string
	ExchangeRate   *float64
	EstimatedGDP   *float64
	FlagURL        string
	LastRefreshedAt time.Time
}