package cache

import (
	"context"
	"encoding/json"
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
		Addr:     os.Getenv("REDIS_HOST"), // e.g. "localhost:6379"
		Password: "",
		DB:       0,
	})

	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("✅ Connected to Redis successfully")
}

func SetCache(key string, value interface{}, duration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return Rdb.Set(Ctx, key, data, duration).Err()
}

func GetCache(key string, target interface{}) (bool, error) {
	data, err := Rdb.Get(Ctx, key).Bytes()
	if err == redis.Nil {
		return false, nil // cache miss
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(data, target)
}

func DeleteCache(key string) error {
	_, err := Rdb.Del(Ctx, key).Result()
	if err != nil {
		return err
	}

	return nil
}
