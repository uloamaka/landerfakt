package cache

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	Ctx = context.Background()
	Rdb *redis.Client
)

const TTL = 30 * time.Minute

func InitRedis() {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_HOST"), 
		Password: "",
		DB:       0,
	})

	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Connected to Redis successfully")
}

func SetExchangeRateCache(currency string, rate float64) error {
	return Rdb.Set(Ctx, "ex_rate_cache:"+currency, rate, TTL).Err()
}

func GetExchangeRateCache(currency string) (float64, bool) {
	val, err := Rdb.Get(Ctx, "ex_rate_cache:"+currency).Float64()
	if err != nil {
		return 0, false
	}
	return val, true
}